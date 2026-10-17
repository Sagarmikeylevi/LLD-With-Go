# Topic 05 Test: Enums and Constants

## Part A — Theory Questions (5 marks)

**Q1.** What does this print and why?
```go
type Color int

const (
    Red Color = iota
    Green
    Blue
)

var c Color
fmt.Println(c)
```

**Q2.** What's wrong with this enum definition?
```go
type Status int

const (
    Active  Status = iota // 0
    Inactive              // 1
    Banned                // 2
)

var userStatus Status
if userStatus == Active {
    fmt.Println("user is active")
}
```

**Q3.** Given these definitions, what do A, B, C, D equal? What does `perms & B != 0` return when `perms := A | C`, and why?
```go
const (
    A Permission = 1 << iota
    B
    C
    D
)

perms := A | C
fmt.Println(perms & B != 0)
```

**Q4.** What's the difference between `&^` and `^` when used with bitmask permissions?

**Q5.** When should you use a `string`-based enum over an `int`-based enum? Give one concrete example.

## Part B — Coding Task (3 marks)

Build a **TrafficLight** system:

- `TrafficLight` enum with `iota` (Unknown, Red, Yellow, Green) — skip-zero, add count sentinel
- `Action` bitmask flags using `1 << iota`: `Stop`, `SlowDown`, `Go`, `PedestrianCross`
- `String()` and `IsValid()` on `TrafficLight`
- `String()` on `Action` that works for both single and combined actions (avoid infinite recursion)
- A function `AllowedActions(light TrafficLight) Action` that returns:
  - Red → `Stop | PedestrianCross`
  - Yellow → `SlowDown`
  - Green → `Go`
- A function `DescribeLight(light TrafficLight)` that prints the light name and all its allowed actions in a readable way
- In `main()`, demonstrate: loop through all valid lights printing their actions, validate an invalid light (e.g. `TrafficLight(99)`), grant an extra action to a light, revoke an action from a light

**Pass mark: 6/8**
