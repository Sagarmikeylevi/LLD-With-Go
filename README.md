# LLD With Go

Low-Level Design concepts and problems implemented in idiomatic Go.

## Modules

### 01 — Go Foundations

1. Structs and Methods
2. Interfaces
3. Embedding
4. Errors
5. Enums and Constants
6. Packages and Visibility
7. Testing

### 02 — OOP in Go

1. Encapsulation
2. Abstraction
3. Polymorphism
4. Composition over Inheritance
5. Coupling and Cohesion
6. Dependency Injection
7. DRY, KISS, and YAGNI

### 03 — SOLID

1. Single Responsibility
2. Open-Closed
3. Liskov Substitution
4. Interface Segregation
5. Dependency Inversion
6. Checkpoint Refactor

### 04 — Design Patterns

1. Strategy
2. Factory
3. Observer
4. State
5. Builder (Functional Options)
6. Singleton
7. Decorator
8. Command
9. Chain of Responsibility
10. Adapter
11. Facade
12. Template Method
13. Composite
14. When Not to Use Patterns

### 05 — Concurrency

1. Goroutines and WaitGroup
2. Mutex, RWMutex, and Atomic
3. Channels
4. Worker Pool and Pipelines
5. Context
6. Making a Design Thread Safe

### 06 — Problems

See [PROBLEMS.md](06-problems/PROBLEMS.md) for the full list of 25 LLD problems.

## Topic Structure

Each topic follows a consistent layout:

```
topic/
  README.md                          — Concept explanation
  Problems/
    01_Problem/
      exercise.txt                   — What to build
      Solution/                      — Implementation
```

`README.md` teaches the concept. `exercise.txt` describes the coding task. `Solution/` contains the code.
