# Parking Lot System

## Problem

Design a Parking Lot System that supports multiple floors with different slot sizes. The system should park vehicles in the best-fit slot on the lowest available floor, upgrade to a larger slot if needed, generate fees based on parking duration, and process checkouts.

---

## Functional Requirements

1. Create a parking lot with configurable fee rates per slot size.
2. Add floors with a specified number of slots per size (Small, Medium, Large).
3. Park a vehicle by assigning the best-fit slot on the lowest available floor.
4. If no exact-size slot is available, upgrade to the next larger size.
5. Generate a parking fee based on duration (ceiling hours x rate per size).
6. Process checkout — mark the slot as available and the ticket as paid.
7. Fee must be generated before checkout is allowed.

---

## Non-Functional Requirements

1. The system should handle concurrent parking requests safely.
