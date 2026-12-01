# gopher-exchange
Stock Exchange Implemented in Golang with FIX protocol, Order Types, Matching engine, UDP Publishing to clients, Session Management, and RISK module

# High Level Design
![High Level Design](docs/HLD.png)

# Order Types & Time-in-Force Examples:
```
Every order answers two separate questions:

What price will I accept? That's the order type: Limit (this price or better) or Market (any price).
What happens to the part that doesn't fill? That's the time-in-force: rest in the book (GTC/Day), cancel it (IOC), or reject the whole order (FOK).
```
Example of Limit Order : 
![alt text](/docs/LimitOrder.png)

Example of Time-in-Force :
![alt text](docs/TimeInForce.png)