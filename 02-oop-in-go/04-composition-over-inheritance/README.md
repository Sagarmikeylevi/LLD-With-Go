# Topic 04: Composition over Inheritance

## What it is

In classical OOP (Java, C++, C#), **inheritance** is the primary tool for code reuse — a `Dog` class extends `Animal`, inheriting all its fields and methods. A deep hierarchy builds up: `Animal → Pet → Dog → GoldenRetriever`.

Go has **no inheritance**. No `extends`, no `super`, no class hierarchies. This is deliberate — not a limitation, but a design choice. Instead, Go uses **composition**: you build complex types by combining simpler ones, rather than deriving new types from existing ones.

"Composition over inheritance" is an OOP design principle that says: **prefer assembling objects from smaller parts rather than inheriting behavior from a parent class**. Go doesn't just prefer this — it enforces it. There is no other option.

## Why inheritance is problematic

Even in languages that support inheritance, experienced developers avoid deep hierarchies. Here's why:

### The fragile base class problem

Changing a parent class breaks child classes in unexpected ways:

```text
Animal
  └── Pet
        └── Dog
              └── GoldenRetriever
```

If `Animal.Move()` changes behavior, every subclass inherits the change — whether they want it or not. The deeper the hierarchy, the more fragile it becomes.

### The gorilla-banana problem

> "You wanted a banana but you got a gorilla holding the banana and the entire jungle." — Joe Armstrong

Inheritance forces you to take **everything** the parent has, even if you only need one small piece. A `LoggingHTTPServer` that extends `HTTPServer` to add logging also inherits connection pooling, TLS configuration, and routing — all tightly coupled.

### Diamond problem

When a class inherits from two parents that share a common ancestor, which version of the shared method does it get? Languages solve this differently (C++ has virtual inheritance, Python has MRO), but it's inherent complexity from the inheritance model.

### Rigid type relationships

Inheritance creates **is-a** relationships that are hard to undo. Once `Dog extends Animal` ships, every consumer depends on that hierarchy. Changing `Dog` to not be an `Animal` is a breaking change.

## The Go way: composition

### Struct embedding — Go's composition mechanism

Go uses **embedding** to compose types. You place one struct inside another without giving it a field name:

```go
type Engine struct {
    horsepower int
    fuelType   string
}

func (e *Engine) Start() string {
    return fmt.Sprintf("%s engine started (%d HP)", e.fuelType, e.horsepower)
}

func (e *Engine) Stop() string {
    return "engine stopped"
}

type Car struct {
    Engine          // embedded — Car "has an" Engine
    brand  string
    model  string
}
```

Now `Car` can call `Engine` methods directly:

```go
c := Car{
    Engine: Engine{horsepower: 200, fuelType: "petrol"},
    brand:  "Toyota",
    model:  "Camry",
}

fmt.Println(c.Start())  // "petrol engine started (200 HP)"
fmt.Println(c.Stop())   // "engine stopped"
```

`c.Start()` is shorthand for `c.Engine.Start()`. The methods are **promoted** — they appear on `Car` as if `Car` defined them. But this is **not** inheritance:

| Inheritance (Java) | Embedding (Go) |
|---|---|
| `Car` **is an** `Animal` | `Car` **has an** `Engine` |
| `Car` IS the parent type | `Car` CONTAINS the embedded type |
| Parent methods see child state | Embedded type only sees its own fields |
| Overriding changes dispatch | You can shadow promoted methods but there's no virtual dispatch |
| Single hierarchy forced | Embed as many types as you want |

### The critical difference: no `this`/`self` polymorphism

In inheritance, when a parent method calls another method, it dispatches to the child's override. In Go embedding, the embedded type's methods **always** operate on the embedded type, not the outer struct:

```go
type Base struct{}

func (b Base) Name() string  { return "Base" }
func (b Base) Greet() string { return "Hello from " + b.Name() }  // always calls Base.Name()

type Derived struct {
    Base
}

func (d Derived) Name() string { return "Derived" }

func main() {
    d := Derived{}
    fmt.Println(d.Name())   // "Derived" — Derived.Name() is called directly
    fmt.Println(d.Greet())  // "Hello from Base" — NOT "Hello from Derived"
}
```

`Greet()` calls `Base.Name()`, not `Derived.Name()`. There is no virtual method table, no dynamic dispatch through the parent. If you need that behavior, use **interfaces** — that's where Go does polymorphism.

### Embedding interfaces

You can embed interfaces in structs too. This means the struct satisfies the interface, and the concrete implementation is provided at construction:

```go
type Notifier interface {
    Send(to, message string) error
}

type LoggingNotifier struct {
    Notifier              // embedded interface
    logger   *log.Logger
}

func (ln *LoggingNotifier) Send(to, message string) error {
    ln.logger.Printf("sending to %s: %s", to, message)
    return ln.Notifier.Send(to, message)  // delegate to the wrapped implementation
}
```

This is the **decorator pattern** through composition — `LoggingNotifier` wraps any `Notifier`, adds logging, and delegates. No inheritance needed.

### Multiple embedding — no diamond problem

Go lets you embed multiple types. If two embedded types have a method with the same name, the compiler raises an ambiguity error at the call site — you must explicitly qualify which one you mean:

```go
type Reader struct{}
func (r Reader) Read() string { return "reading" }

type Writer struct{}
func (w Writer) Read() string { return "writer reading" }  // same name

type ReadWriter struct {
    Reader
    Writer
}

// rw.Read() → compile error: ambiguous selector
// Fix: rw.Reader.Read() or rw.Writer.Read()
```

No silent wrong behavior, no diamond problem — the compiler forces you to be explicit.

## Composition patterns in LLD

### Pattern 1: Has-a relationships

The most natural use. An entity *has* components:

```go
type ParkingLot struct {
    name     string
    floors   []*Floor
    pricing  PricingStrategy
    notifier Notifier
}

type Floor struct {
    level int
    spots []*Spot
}

type Spot struct {
    id       string
    size     SpotSize
    vehicle  Vehicle
    occupied bool
}
```

`ParkingLot` has floors. Floors have spots. No hierarchy — just objects containing other objects.

### Pattern 2: Behavior composition via interfaces

Instead of inheriting behavior, compose it through interface fields:

```go
type OrderService struct {
    payment  PaymentProcessor    // behavior: how to pay
    notifier Notifier            // behavior: how to notify
    store    OrderStore          // behavior: how to persist
}

func NewOrderService(p PaymentProcessor, n Notifier, s OrderStore) *OrderService {
    return &OrderService{payment: p, notifier: n, store: s}
}

func (o *OrderService) PlaceOrder(order *Order) error {
    if err := o.payment.Pay(order.Total()); err != nil {
        return fmt.Errorf("payment failed: %w", err)
    }
    if err := o.store.Save(order); err != nil {
        return fmt.Errorf("saving order: %w", err)
    }
    o.notifier.Send(order.CustomerID(), "Order placed successfully")
    return nil
}
```

Each behavior is an interface. You can swap any of them independently. In inheritance, you'd need a complex hierarchy to get the same flexibility.

### Pattern 3: Decorator through embedding

Add behavior to an existing type without modifying it:

```go
type Store interface {
    Get(key string) (string, error)
    Set(key string, value string) error
}

// InMemoryStore is the base implementation
type InMemoryStore struct {
    data map[string]string
}

func (s *InMemoryStore) Get(key string) (string, error) {
    v, ok := s.data[key]
    if !ok {
        return "", fmt.Errorf("key not found: %s", key)
    }
    return v, nil
}

func (s *InMemoryStore) Set(key string, value string) error {
    s.data[key] = value
    return nil
}

// LoggingStore wraps any Store and adds logging
type LoggingStore struct {
    Store                // embedded interface — delegates all methods
    logger *log.Logger
}

func (ls *LoggingStore) Set(key string, value string) error {
    ls.logger.Printf("SET %s = %s", key, value)
    return ls.Store.Set(key, value)  // delegate to wrapped store
}
```

`LoggingStore` overrides `Set` to add logging, and `Get` is automatically promoted from the embedded `Store`. Stack multiple decorators: `LoggingStore{Store: &MetricsStore{Store: &InMemoryStore{}}}`.

### Pattern 4: Rewriting inheritance as composition

Java design:
```java
class Animal {
    String name;
    void makeSound() { }
}
class Dog extends Animal {
    void makeSound() { System.out.println("Woof"); }
    void fetch() { }
}
class Cat extends Animal {
    void makeSound() { System.out.println("Meow"); }
    void purr() { }
}
```

Go equivalent — no hierarchy:
```go
type Animal interface {
    Name() string
    MakeSound() string
}

type Dog struct {
    name string
}

func (d *Dog) Name() string      { return d.name }
func (d *Dog) MakeSound() string { return "Woof" }
func (d *Dog) Fetch() string     { return d.name + " fetches the ball" }

type Cat struct {
    name string
}

func (c *Cat) Name() string      { return c.name }
func (c *Cat) MakeSound() string { return "Meow" }
func (c *Cat) Purr() string      { return c.name + " purrs" }
```

`Dog` and `Cat` both satisfy `Animal` through implicit interface satisfaction. No shared base class. Each type owns its own data and behavior. If `Dog` and `Cat` share common logic, extract it into a helper function or a shared struct to embed — don't fake inheritance.

## When embedding is the wrong choice

Embedding is powerful but not always appropriate:

- **Don't embed just to save typing** — if you don't want all promoted methods, use a named field instead
- **Don't embed to fake inheritance** — embedding a `Person` struct in `Employee` and expecting virtual dispatch will not work
- **Don't embed when the relationship is "uses" not "is made of"** — a `ParkingLot` uses a `PricingStrategy`, it isn't made of one. Use a named interface field, not embedding.

```go
// Embedding: promoted methods make sense on the outer type
type LoggingNotifier struct {
    Notifier  // yes — LoggingNotifier IS a Notifier with extras
}

// Named field: the outer type uses this, doesn't want its methods promoted
type ParkingLot struct {
    pricing PricingStrategy  // yes — ParkingLot uses pricing, doesn't expose Calculate()
}
```

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Trying to simulate Java-style inheritance | No virtual dispatch — embedded methods don't see the outer type | Use interfaces for polymorphism, embedding for composition |
| Deep embedding chains | `A` embeds `B` embeds `C` embeds `D` — same fragility as deep inheritance | Keep embedding shallow (1-2 levels) |
| Embedding everything | Promotes methods you don't want on the outer type | Use named fields when you don't want method promotion |
| Embedding a mutex without care | `sync.Mutex` methods (`Lock`, `Unlock`) get promoted — callers can lock your struct from outside | Use a named field: `mu sync.Mutex` |
| Not using interfaces for polymorphism | Expecting embedding to give virtual dispatch | Interfaces are Go's polymorphism tool, not embedding |

## Key takeaways

| Concept | Go mechanism |
|---|---|
| No inheritance | Go has no `extends`, `super`, or class hierarchies |
| Composition | Build types by combining smaller types (struct fields, embedding) |
| Struct embedding | Place a type inside another without a field name — methods are promoted |
| Not virtual dispatch | Embedded methods always operate on the embedded type, not the outer struct |
| Interface embedding | Embed an interface in a struct to wrap/decorate behavior |
| Multiple embedding | Embed multiple types; compiler catches ambiguity |
| Polymorphism | Use interfaces, not embedding |
| When to embed | When promoted methods make sense on the outer type |
| When NOT to embed | When you just "use" something — use a named field instead |

## Exercises

**Exercise 1 — Vehicle system with composition:**

Build a vehicle system that avoids inheritance entirely:

- Create an `Engine` struct with fields `fuelType` (string) and `horsepower` (int), and methods `Start() string` and `Stop() string`
- Create a `GPS` struct with a method `CurrentLocation() string` (return a dummy location)
- Create a `Car` struct that embeds `Engine` and `GPS`, and adds its own fields (`brand`, `model`)
- Create a `Motorcycle` struct that embeds `Engine` only (no GPS)
- Demonstrate that `Car` can call `Start()`, `Stop()`, and `CurrentLocation()` directly through promotion
- Write tests verifying that promoted methods work correctly and that `Car` and `Motorcycle` share no base class

**Exercise 2 — Decorator through composition:**

Build a layered notification system using the decorator pattern:

- Define a `Notifier` interface: `Send(to, message string) error`
- Implement `BaseNotifier` (prints the message to stdout)
- Implement `LoggingNotifier` that embeds the `Notifier` interface — logs every call, then delegates to the wrapped notifier
- Implement `RetryNotifier` that embeds the `Notifier` interface — retries up to N times on error, then delegates
- Stack them: `RetryNotifier{Notifier: &LoggingNotifier{Notifier: &BaseNotifier{}}}`
- Write tests proving each layer adds its behavior and that layers can be composed in any order
