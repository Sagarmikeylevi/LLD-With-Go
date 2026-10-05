# Topic 02 Test: Interfaces

## Part A — Theory Questions (5 marks)

**Q1.** What's the output? Why?
```go
type Speaker interface {
    Speak() string
}

type Dog struct{}
func (d Dog) Speak() string { return "Woof" }

type Cat struct{}
func (c *Cat) Speak() string { return "Meow" }

func main() {
    var s Speaker

    s = Dog{}
    fmt.Println(s.Speak())

    s = Cat{}
    fmt.Println(s.Speak())
}
```

**Q2.** What's the difference between a nil interface and an interface holding a nil pointer? Given the code below, what does each `Println` output?
```go
type Logger interface {
    Log(msg string)
}

type FileLogger struct{}
func (f *FileLogger) Log(msg string) { fmt.Println(msg) }

func main() {
    var l1 Logger
    fmt.Println(l1 == nil)

    var f *FileLogger
    var l2 Logger = f
    fmt.Println(l2 == nil)
}
```

**Q3.** Why does Go convention say "accept interfaces, return structs"? What problem does it solve?

**Q4.** You have an interface with 8 methods. A new implementation only needs 3 of them. What Go principle is being violated, and how would you fix it?

**Q5.** Why should interfaces be defined where they're consumed (the caller's package) rather than where they're implemented?

## Part B — Coding Task (3 marks)

Build a **Shape Calculator**:

- Define a `Shape` interface with `Area() float64` and `Perimeter() float64`
- Implement `Circle` (needs radius) and `Rectangle` (needs width and height)
- Constructors: `NewCircle(radius float64)` and `NewRectangle(width, height float64)` — return errors for non-positive values
- Write a function `PrintSummary(shapes []Shape)` that loops through the slice and prints each shape's area and perimeter
- In `main`, create a mix of circles and rectangles, put them in a `[]Shape`, and call `PrintSummary`

**Pass mark: 6/8**
