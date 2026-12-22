# Parking Lot

## Problem Statement

Design a parking lot system that can manage multiple floors and vehicle sizes. The system should be able to park vehicles, generate fees, and process checkouts.

> This is how an interviewer typically opens the problem — open-ended, minimal detail. The candidate is expected to ask clarifying questions to define scope.

**Clarifying questions to ask:**
- How many floors? Multiple vehicle sizes?
- How is the fee calculated?
- Do we need to track entry/exit per vehicle?
- Should the system handle concurrent parking requests?

---

## Requirements

**Functional:**
- Support multiple floors, each with configurable slot counts per size
- Three slot sizes: Small, Medium, Large
- Park a vehicle — assign the best-fit slot on the lowest available floor
- If no exact-size slot is available, upgrade to a larger slot
- Generate parking fee based on duration (ceiling hours × rate per size)
- Process checkout — mark slot as available, mark ticket as paid

**Constraints / Assumptions:**
- In-memory storage (no persistence)
- Fee must be generated before checkout
- Exit time must be after entry time
- System must be safe for concurrent parking requests

---

## Entities

```
ParkingLot
├── Id
└── Rates map[Size]float64       // fee rate per slot size

Floor
├── Id
├── ParkingLot *ParkingLot
├── FloorNum int
└── Capacity int

Slot
├── Id
├── Floor *Floor
├── SlotType Size
└── IsAvailable bool

Vehicle
├── Id
├── VehicleType Size
└── ContactNumber string

Ticket
├── Id
├── ParkingLot *ParkingLot
├── Vehicle *Vehicle
├── Slot *Slot
├── EntryTime time.Time
├── ExitTime time.Time
├── Price float64
└── Status TicketStatus         // unpaid | paid
```

---

## Design

### Layer Structure

```
main.go                  — wires dependencies, runs demo
parkingLot/
├── service.go           — business logic + repository interfaces
├── entity/              — plain data structs
├── repositories/        — in-memory implementations
└── types/               — Size, TicketStatus enums
```

### Key Design Decisions

**Repository interfaces defined in service.go (DIP)**
The service depends on abstractions, not concrete implementations. Each interface is defined where it is consumed — the service package — not where it is implemented. Concrete structs in the `repositories` package are unexported; only constructors are exposed.

**Slot assignment: best-fit + lowest floor**
`ParkVehicle` tries the requested size first, then upgrades to larger sizes if needed. Within each size, it prefers the lowest floor number. This matches real-world parking lot behavior.

**Atomic slot claiming (TOCTOU fix)**
Instead of a separate check (`GetAvailableSlotsByType`) + mark (`MarkSlotOccupied`) — which creates a window where two goroutines can claim the same slot — `ClaimSlot` does both under a single mutex lock. No gap, no double-booking.

**Fee calculation: ceiling hours**
`math.Ceil` ensures partial hours are billed as full hours. A vehicle parked for 2h 30m is charged for 3 hours.

**Ticket lifecycle**
```
parked → fee generated → paid
```
Checkout is blocked if fee has not been generated. Double checkout is blocked if ticket is already paid.

---

## Concurrency

The critical concurrent scenario: multiple vehicles trying to park simultaneously.

**Problem — TOCTOU race:**
```
Goroutine A: sees slot X available  ← check
Goroutine B: sees slot X available  ← check (before A marks it)
Goroutine A: marks slot X occupied  ← act
Goroutine B: marks slot X occupied  ← act — double booking
```

**Fix — atomic ClaimSlot:**
```go
func (r *slotRepository) ClaimSlot(floorId string, slotType types.Size) *entity.Slot {
    r.mu.Lock()
    defer r.mu.Unlock()
    for _, slot := range r.slots {
        if slot.Floor.Id == floorId && slot.SlotType == slotType && slot.IsAvailable {
            slot.IsAvailable = false  // check and mark under same lock
            return slot
        }
    }
    return nil
}
```

All repository maps on the concurrent path (`slotRepository`, `vehicleRepository`, `ticketRepository`) are protected with `sync.Mutex` or `sync.RWMutex`.

---

## What is NOT covered

- Payment processing
- Vehicle license plate tracking
- Reservation / pre-booking
- Persistent storage
- Multiple parking lot management
- Real-time slot display
