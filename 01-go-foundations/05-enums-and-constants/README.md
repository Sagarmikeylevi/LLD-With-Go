# Topic 05: Enums and Constants

## What it is

Go has no `enum` keyword. Instead, you build enums from two primitives: **constants** (`const`) and **iota** — a compile-time counter that auto-increments inside a `const` block. Combined with a named type, this gives you type-safe enumerations that are idiomatic, efficient, and expressive enough for any LLD problem.

## Constants — the foundation

Constants are immutable values known at compile time. They can be **typed** or **untyped**.

```go
// Untyped constants — flexible, adapt to context
const Pi = 3.14159
const MaxRetries = 3

// Typed constants — fixed to a specific type
const Timeout time.Duration = 30 * time.Second
const MaxSlots int = 500
```

**Untyped constants** are more flexible — Go infers the type based on where you use them. This is why `MaxRetries` works with both `int` and `int64` without casting. **Typed constants** are explicit and prevent accidental misuse.

### Grouping constants

```go
const (
    DefaultPort    = 8080
    DefaultTimeout = 30 * time.Second
    MaxConnections = 100
)
```

## `iota` — Go's enum builder

`iota` starts at `0` and increments by `1` for each line in a `const` block. It resets to `0` in every new `const` block.

```go
type Direction int

const (
    North Direction = iota // 0
    East                   // 1
    South                  // 2
    West                   // 3
)
```

Every line after the first repeats the expression from the first line — so `East` is implicitly `Direction = iota`, which evaluates to `1`, and so on.

### Why a named type matters

Without a named type, your "enum" is just an `int`. With one, the compiler catches misuse:

```go
type Color int
type Size int

const (
    Red   Color = iota
    Green
    Blue
)

const (
    Small Size = iota
    Medium
    Large
)

func Paint(c Color) { /* ... */ }

Paint(Red)   // fine
Paint(Small) // compile error: cannot use Small (type Size) as type Color
```

This is how Go gives you type safety without an `enum` keyword.

## Common `iota` patterns

### Skip zero — the invalid/unknown value

The zero value of any `int`-based type is `0`. If your enum starts at `0`, an uninitialized variable silently becomes a valid value. Fix this:

```go
type OrderStatus int

const (
    OrderStatusUnknown    OrderStatus = iota // 0 — invalid, catches unset fields
    OrderStatusPending                        // 1
    OrderStatusConfirmed                      // 2
    OrderStatusDelivered                      // 3
    OrderStatusCancelled                      // 4
)
```

Now a `var status OrderStatus` defaults to `OrderStatusUnknown`, which you can check and reject — instead of silently treating it as a valid state.

### Skip zero with a blank identifier

If you don't want the unknown value to have a name:

```go
type Suit int

const (
    _        Suit = iota // 0 skipped
    Hearts               // 1
    Diamonds             // 2
    Clubs                // 3
    Spades               // 4
)
```

### Bitmask / flag enums

Use `iota` with bit shifts for flags that can be combined:

```go
type Permission int

const (
    Read    Permission = 1 << iota // 1
    Write                          // 2
    Execute                        // 4
)

// Combine with bitwise OR
userPerms := Read | Write // 3
```

Check flags:

```go
func HasPermission(perms, flag Permission) bool {
    return perms&flag != 0
}

HasPermission(userPerms, Read)    // true
HasPermission(userPerms, Execute) // false
```

This pattern shows up in LLD for things like user roles, notification preferences, and access control.

### Start at a specific value

```go
type HTTPStatus int

const (
    StatusOK          HTTPStatus = 200
    StatusCreated     HTTPStatus = 201
    StatusBadRequest  HTTPStatus = 400
    StatusNotFound    HTTPStatus = 404
    StatusServerError HTTPStatus = 500
)
```

When values aren't sequential, just assign them explicitly — `iota` isn't always the right tool.

### Counting enum members

```go
type Weekday int

const (
    Monday Weekday = iota
    Tuesday
    Wednesday
    Thursday
    Friday
    Saturday
    Sunday
    weekdayCount // unexported — not a valid weekday, just the count
)

// weekdayCount == 7
```

Useful for sizing arrays or validating bounds.

## String representation — the `String()` method

Raw ints are useless in logs and debug output. Always add a `String()` method:

```go
type PaymentMethod int

const (
    PaymentMethodUnknown PaymentMethod = iota
    Cash
    CreditCard
    DebitCard
    UPI
)

func (p PaymentMethod) String() string {
    switch p {
    case Cash:
        return "Cash"
    case CreditCard:
        return "CreditCard"
    case DebitCard:
        return "DebitCard"
    case UPI:
        return "UPI"
    default:
        return "Unknown"
    }
}
```

Now `fmt.Println(CreditCard)` prints `"CreditCard"` instead of `"2"`.

By implementing `String()`, your type satisfies `fmt.Stringer` — this is the interface `fmt.Println`, `fmt.Sprintf("%v")`, and friends use to print human-readable output.

## Validation

Enums in Go are just integers — nothing stops someone from writing `PaymentMethod(99)`. Validate at boundaries:

```go
func (p PaymentMethod) IsValid() bool {
    return p > PaymentMethodUnknown && p <= UPI
}

// Or use the count sentinel
func (w Weekday) IsValid() bool {
    return w >= Monday && w < weekdayCount
}
```

Always validate enum values coming from external input (API requests, config files, user input).

## String-based enums

Sometimes `int` isn't the right backing type — especially for values that come from JSON, configs, or databases:

```go
type VehicleType string

const (
    Car        VehicleType = "CAR"
    Motorcycle VehicleType = "MOTORCYCLE"
    Truck      VehicleType = "TRUCK"
    Bus        VehicleType = "BUS"
)
```

**Tradeoffs:**

| | `int`-based | `string`-based |
|---|---|---|
| Memory | Smaller (8 bytes) | Larger (16+ bytes) |
| Comparison speed | Faster | Slower |
| JSON/DB readability | Need mapping | Naturally readable |
| `iota` support | Yes | No |

Use `string`-based enums when the value is frequently serialized/deserialized and human readability matters more than performance.

## Enums in LLD — real patterns

### State machines

```go
type VendingState int

const (
    StateIdle VendingState = iota
    StateHasCoins
    StateItemSelected
    StateDispensing
)
```

State enums drive the state pattern — every state machine in LLD starts with an enum like this.

### Vehicle types in a parking lot

```go
type VehicleType int

const (
    VehicleTypeUnknown VehicleType = iota
    TwoWheeler
    FourWheeler
    HeavyVehicle
)

type SlotType int

const (
    SlotTypeUnknown SlotType = iota
    SmallSlot
    MediumSlot
    LargeSlot
)
```

### Naming convention

Go convention is to **prefix enum values with the type name** when the values aren't self-explanatory:

```go
// Good — clear what these belong to
OrderStatusPending
OrderStatusConfirmed
VehicleTypeTwoWheeler

// Also fine — when the type context is obvious
Cash       // PaymentMethod
CreditCard // PaymentMethod
Red        // Color
North      // Direction
```

The prefix avoids name collisions and makes code self-documenting.

## Key takeaways for LLD

| Concept | Why it matters |
|---|---|
| Named type + `iota` = enum | Type safety without an `enum` keyword |
| Zero value is unknown/invalid | Catches uninitialized fields — critical for state machines |
| `String()` method | Readable logs and debug output |
| Validate at boundaries | Enums are just ints — external input can be anything |
| Bitmask with `1 << iota` | Combinable flags for permissions, preferences |
| String-based for serialization | When JSON/DB readability matters more than performance |
| Prefix names with type | Avoids collisions, self-documenting code |

## Exercise

Write the code yourself, then paste it back for review.

**Library access control system:** Model a library where members have different roles and permissions.

- `MemberRole` enum (Unknown, Student, Teacher, Librarian) — use `iota` with skip-zero, add `String()` and `IsValid()`, use the count sentinel for validation
- `BookCategory` string-based enum (Fiction, Science, History, Reference) — show when string enums make sense
- `Permission` bitmask flags (Borrow, Return, Reserve, AddBook, RemoveBook, ManageMembers) — use `1 << iota`
- Default role permissions: `Student = Borrow | Return`, `Teacher = Borrow | Return | Reserve`, `Librarian = all permissions`
- Write `HasPermission`, `Grant`, and `Revoke` functions
- Write a `DescribeAccess(role MemberRole)` function that prints the role name and lists all its permissions in a readable way
- In `main()`, create members with different roles, check permissions, grant a student Reserve access, revoke a teacher's Reserve access, reject an invalid role — demonstrate everything working together
