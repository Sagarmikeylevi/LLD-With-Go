# Topic 03 Test: Embedding

## Part A — Theory Questions (5 marks)

**Q1.** What's the output? Why?
```go
type Engine struct {
    Horsepower int
}

func (e Engine) Start() string {
    return fmt.Sprintf("Engine started with %d HP", e.Horsepower)
}

type Car struct {
    Engine
    Model string
}

func (c Car) Start() string {
    return fmt.Sprintf("%s: %s", c.Model, c.Engine.Start())
}

func main() {
    c := Car{Engine: Engine{Horsepower: 150}, Model: "Swift"}
    fmt.Println(c.Start())
    fmt.Println(c.Engine.Start())
}
```

**Q2.** What's the output? Explain the receiver trap.
```go
type Base struct {
    Name string
}

func (b Base) Greet() string {
    return "Hello, " + b.Who()
}

func (b Base) Who() string {
    return "Base"
}

type Admin struct {
    Base
}

func (a Admin) Who() string {
    return a.Name
}

func main() {
    a := Admin{Base: Base{Name: "Sagar"}}
    fmt.Println(a.Greet())
    fmt.Println(a.Who())
}
```

**Q3.** What happens if you embed `*T` (pointer) instead of `T` (value), and the pointer is nil? Will the code compile? What happens at runtime when you call a promoted method?

**Q4.** You embed `BaseEntity` in both `User` and `Order`. Both satisfy an `Entity` interface through the embedded methods. Is this true or false — and explain why.

**Q5.** When would you use a named field (`emp Employee`) instead of embedding (`Employee`)? Give a concrete example.

## Part B — Coding Task (3 marks)

Build a **Vehicle Fleet**:

- `BaseVehicle` struct with `LicensePlate string`, `Model string`, and an unexported `mileage float64`
- Constructor `NewBaseVehicle(plate, model string, mileage float64)` — error if mileage is negative
- Method `Drive(km float64)` that adds to mileage, and `GetMileage() float64`
- Method `Summary() string` that returns `"[plate] model — 1234.00 km"`
- `Truck` struct that embeds `*BaseVehicle` and adds `cargoCapacity float64`
- Constructor `NewTruck(plate, model string, mileage, cargoCapacity float64)` — error if cargo capacity is non-positive
- `Truck` shadows `Summary()` to append `" | cargo: 5000.00 kg"`
- In `main`, create a `Truck`, call `Drive`, and print both `t.Summary()` and `t.BaseVehicle.Summary()` to show shadowing vs original

**Pass mark: 6/8**
