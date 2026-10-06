# Topic 03: Embedding

## What it is

Embedding is Go's replacement for inheritance. Instead of "Dog **is a** Animal" (class hierarchy), Go says "Dog **has a** Animal's fields and methods." You embed one struct inside another, and the outer struct gets all the inner struct's fields and methods **promoted** — you can call them directly as if they belonged to the outer struct.

## Struct embedding

```go
type Address struct {
    City    string
    PinCode string
}

type Employee struct {
    Name string
    Address  // embedded — not a named field
}
```

Now `Employee` has `City` and `PinCode` promoted:

```go
emp := Employee{
    Name: "Sagar",
    Address: Address{City: "Mumbai", PinCode: "400001"},
}

fmt.Println(emp.City)       // promoted — works directly
fmt.Println(emp.Address.City) // explicit — also works
```

Both access the same field. The promoted version is syntactic sugar.

## Method promotion

Methods on the embedded type are also promoted:

```go
func (a Address) FullAddress() string {
    return fmt.Sprintf("%s - %s", a.City, a.PinCode)
}

// Employee gets FullAddress() for free
fmt.Println(emp.FullAddress()) // "Mumbai - 400001"
```

This is how Go achieves code reuse — not through inheritance, but through composition with promotion.

## Overriding promoted methods

The outer struct can define its own method with the same name — it **shadows** the embedded one:

```go
func (e Employee) FullAddress() string {
    return fmt.Sprintf("%s works at %s", e.Name, e.Address.FullAddress())
}

fmt.Println(emp.FullAddress()) // "Sagar works at Mumbai - 400001"
fmt.Println(emp.Address.FullAddress()) // "Mumbai - 400001" — original still accessible
```

The embedded method isn't gone — you can still reach it through the explicit path.

## Embedding and interfaces

This is where embedding gets powerful for LLD. If the embedded type satisfies an interface, the outer type **automatically** satisfies it too:

```go
type Stringer interface {
    String() string
}

type BaseEntity struct {
    ID string
}

func (b BaseEntity) String() string {
    return fmt.Sprintf("Entity(%s)", b.ID)
}

type User struct {
    BaseEntity
    Name string
}

// User satisfies Stringer automatically — String() is promoted from BaseEntity
var s Stringer = User{BaseEntity: BaseEntity{ID: "U-1"}, Name: "Sagar"}
fmt.Println(s.String()) // "Entity(U-1)"
```

No explicit `implements` — embedding + Go's implicit interface satisfaction = free polymorphism.

## Interface embedding

You can also embed interfaces inside other interfaces (you saw this in Topic 02):

```go
type Reader interface {
    Read(p []byte) (int, error)
}

type Writer interface {
    Write(p []byte) (int, error)
}

type ReadWriter interface {
    Reader
    Writer
}
```

Any type that satisfies both `Reader` and `Writer` automatically satisfies `ReadWriter`.

## Embedding is not inheritance

This is the biggest conceptual trap. Key differences:

| Inheritance (Java/C++) | Embedding (Go) |
|---|---|
| `Dog` **is a** `Animal` | `Dog` **has an** `Animal` |
| Subclass can access `protected` members | Embedded fields follow normal export rules |
| Method dispatch is dynamic (vtable) | Promoted methods use the embedded type's receiver |
| Deep hierarchies are common | Embedding is flat — one level |

The receiver trap — this is critical:

```go
type Base struct{}

func (b Base) Greet() string {
    return "Hello from " + b.Name()
}

func (b Base) Name() string {
    return "Base"
}

type Child struct {
    Base
}

func (c Child) Name() string {
    return "Child"
}

c := Child{}
fmt.Println(c.Greet()) // "Hello from Base" — NOT "Hello from Child"
```

`Greet()` is defined on `Base`, so when it calls `b.Name()`, it calls `Base.Name()` — not `Child.Name()`. There's no dynamic dispatch like Java's `this`. The promoted method still has `Base` as its receiver.

## Named field vs embedding

```go
// Embedding — fields and methods are promoted
type Manager struct {
    Employee
}

// Named field — no promotion, explicit access only
type Manager struct {
    emp Employee
}
```

Use embedding when you want the outer type to "act like" the inner type. Use a named field when you just want to "hold" it.

## Pointer embedding

You can embed a pointer to a struct:

```go
type Manager struct {
    *Employee
}
```

This means multiple `Manager` instances could share the same `Employee`. Use this when:
- The embedded struct is expensive to copy
- You need shared state between embedders

But be careful — the pointer can be nil, and calling promoted methods on a nil embedded pointer will panic.

## When to use embedding in LLD

| Use case | Example |
|---|---|
| Shared fields across entities | `BaseEntity` with `ID`, `CreatedAt` embedded in `User`, `Order`, `Product` |
| Reusing behavior | `Account` embedded in `SavingsAccount`, `CurrentAccount` for shared methods |
| Satisfying interfaces via composition | Embed a type that has the methods an interface needs |
| Decorating/wrapping | Embed the original and override specific methods |

## Key takeaways for LLD

| Concept | Why it matters |
|---|---|
| Embedding promotes fields and methods | Code reuse without inheritance |
| Shadowing, not overriding | Outer method hides inner, but inner is still reachable |
| No dynamic dispatch | `Base.Method()` always uses `Base` as receiver — not the embedder |
| Interface satisfaction is automatic | Embed a type → get its interface satisfaction for free |
| Prefer named fields when you don't need promotion | Not everything needs to be embedded |
| Nil pointer embedding panics | If you embed `*T`, make sure it's initialized |
