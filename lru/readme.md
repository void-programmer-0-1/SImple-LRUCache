# LRU Cache in Go (HashMap + Doubly Linked List)

This project implements an **LRU Cache (Least Recently Used)** in **Golang** using:

- **HashMap** for O(1) key lookup
- **Doubly Linked List (DLL)** for O(1) insert/remove/move operations

This design is the standard production approach used in real systems (similar conceptually to cache eviction mechanisms in systems like **Redis/Dragonfly**).

---

## What is LRU?

**LRU = Least Recently Used**

When the cache is full and a new key is inserted:
> the key that was **least recently accessed** will be removed first.

---

## Why HashMap + Doubly Linked List?

To achieve **O(1)** operations for:
- `Get(key)`
- `Put(key, value)`
- eviction

### HashMap
Stores:
So lookup is instant.

### Doubly Linked List
Maintains usage order:
- **Front (head.next)** = Most Recently Used (MRU)
- **Back (tail.prev)** = Least Recently Used (LRU)

So eviction becomes:

---

## Features

- O(1) `Get` and `Put`
- Automatic eviction on capacity overflow
- Clean implementation using dummy `head` and `tail` nodes
- Easy to extend into production-ready cache

---

## API

### Constructor
```go
lru := Constructor(capacity)



| Operation | Time |
| --------- | ---- |
| Get       | O(1) |
| Put       | O(1) |
| Evict     | O(1) |
