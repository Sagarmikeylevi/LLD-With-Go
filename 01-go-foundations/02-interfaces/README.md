# Topic 02: Interfaces

## What it is

An interface is a **contract** — a set of method signatures that a type must have. In LLD, interfaces define what an entity *can do* without locking in *how* it does it. Every time you say "this component should be swappable" (payment methods, notification channels, pricing strategies), you're describing an interface.

## How Go interfaces work

Go interfaces are satisfied **implicitly** — there's no `implements` keyword. If your struct has all the methods an interface lists, it satisfies that interface automatically.

```go
type Notifier interface {
    Notify(userID string, message string) error
}
```

Any struct with a `Notify(string, string) error` method satisfies `Notifier` — no declaration needed.

```go
type EmailNotifier struct{}

func (e *EmailNotifier) Notify(userID string, message string) error {
    fmt.Printf("Email to %s: %s\n", userID, message)
    return nil
}

type SMSNotifier struct{}

func (s *SMSNotifier) Notify(userID string, message string) error {
    fmt.Printf("SMS to %s: %s\n", userID, message)
    return nil
}
```

Both `*EmailNotifier` and `*SMSNotifier` satisfy `Notifier` without knowing about it.

## Accepting interfaces

The power shows up when a function accepts the interface, not the concrete type:

```go
func SendAlert(n Notifier, userID, msg string) error {
    return n.Notify(userID, msg)
}
```

Now `SendAlert` works with email, SMS, push notifications, or any future channel — without changing a single line.

## Keep interfaces small

Go proverb: **"The bigger the interface, the weaker the abstraction."**

```go
// Bad — too many responsibilities in one interface
type UserService interface {
    Create(name string) error
    Delete(id string) error
    SendEmail(id string, msg string) error
    GenerateReport(id string) ([]byte, error)
}

// Good — each interface does one thing
type UserCreator interface {
    Create(name string) error
}

type UserDeleter interface {
    Delete(id string) error
}
```

The stdlib leads by example: `io.Reader` has one method, `io.Writer` has one method. Most interfaces in your LLD designs should have 1-3 methods.

## Interface composition

Build bigger interfaces by combining small ones:

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type ReadWriter interface {
    Reader
    Writer
}
```

This is how Go replaces inheritance hierarchies — small, composable contracts.

## The empty interface and `any`

`any` (alias for `interface{}`) means "any type at all." It's useful in generic containers but sacrifices type safety — use it sparingly.

```go
func PrintAnything(v any) {
    fmt.Println(v)
}
```

In LLD you'll rarely need `any`. Prefer a specific interface.

## Type assertions and type switches

When you have an interface value and need the concrete type back:

```go
// Type assertion — panics if wrong
email := n.(EmailNotifier)

// Safe assertion — check the bool
email, ok := n.(*EmailNotifier)
if !ok {
    fmt.Println("not an EmailNotifier")
}

// Type switch — handle multiple types
switch v := n.(type) {
case *EmailNotifier:
    fmt.Println("email:", v)
case *SMSNotifier:
    fmt.Println("sms:", v)
default:
    fmt.Println("unknown notifier")
}
```

**Warning for LLD:** if you find yourself writing type switches everywhere, you're probably breaking polymorphism. The whole point of interfaces is to *not* care about the concrete type. Type switches are useful at boundaries (deserialization, factory functions), not in domain logic.

## nil interface gotcha

```go
var n Notifier       // nil interface — both type and value are nil
var e *EmailNotifier // nil pointer, but has a concrete type

n = e                // n is NOT nil! It has type *EmailNotifier, value nil
fmt.Println(n == nil) // false
```

An interface is nil only when **both** its type and value are nil. This trips up many Go developers.

## Where to define interfaces

**Go convention: define interfaces where they're used, not where they're implemented.**

```text
// Java style (avoid in Go)
package notifier
type Notifier interface { ... }   // defined next to the implementations

// Go style (prefer)
package alert
type Notifier interface { ... }   // defined in the package that USES the interface
```

This keeps packages decoupled — the consumer defines the contract it needs, and any implementation can satisfy it.

## Key takeaways for LLD

| Concept | Why it matters |
|---|---|
| Implicit satisfaction | Implementations don't depend on the interface package — loose coupling |
| Small interfaces (1-3 methods) | Easier to implement, mock, and swap |
| Accept interfaces, return structs | Functions stay flexible without hiding what they create |
| Define where consumed | Consumer owns the contract — producer stays independent |
| Avoid type switches in domain logic | Use polymorphism; type switches belong at boundaries |
| Composition over inheritance | Combine small interfaces instead of building large ones |
| nil interface trap | An interface holding a nil pointer is not nil itself |
