# gopher-exchange
Stock Exchange Implemented in Golang with FIX protocol, Order Types, Matching engine, UDP Publishing to clients, Session Management, and RISK module

# High Level Design
![High Level Design](docs/HLD.png)

# Order Types & Time-in-Force Examples:
```
Every order answers two separate questions:
1. What price will I accept? That's the order type: Limit (this price or better) or Market (any price).
2. What happens to the part that doesn't fill? That's the time-in-force: rest in the book (GTC/Day), cancel it (IOC), or reject the whole order (FOK).
```
### Example of Limit Order : 
![alt text](/docs/LimitOrder.png)

### Example of Time-in-Force with the order type :
![alt text](docs/TimeInForce.png)

# Memory Pool Design
### The problem:

An exchange handles millions of orders per second, and each one needs an Order object. If you create it with &Order{}:

Each create asks the Go runtime for memory. Usually that's fast, but sometimes it's slow, and you can't predict which.
Every live Order is something the garbage collector has to track and scan.
The slow cases land on random orders, so your 99.99th-percentile latency gets bad. Exchanges care about that number more than the average.

I ran a quick check (5M orders, noisy, one machine):


| Approach | Worst single alloc | GC cycles |
|---|---:|---:|
| new-per-order | 487µs | 3 |
| pool (one big slice, fill) | 55µs | 1 |

The totals were similar (285ms vs 227ms). The difference is in the worst case. The pool's 55µs is a startup cost, because the OS has to hand over fresh memory pages. The pool pays it once at startup, so nothing is left to pay at trading time.


### The solution:
The solution is to use a memory pool. The pool pre-allocates a large slice of Order objects and reuses them instead of creating new ones for each order. This reduces the number of allocations and garbage collection cycles, improving performance and reducing latency.
1. Allocate one big slice of Orders at startup. After that, nothing allocates and the GC has nothing new to track.
2. Alloc and Free become a few integer moves on the free chain, so the cost is always the same, with no surprises.
3. Orders are stored side by side in memory, so the CPU cache loads neighbours for free.

```
BEFORE (new per order)             AFTER (pool)
 scattered on the heap              one block
 [O]   [O]      [O]                [O][O][O][O][O][O]...
   [O]     [O]  [O]                 ^ free chain threads through them
 GC must find them all
```