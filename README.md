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