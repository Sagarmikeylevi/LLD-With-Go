# Checkpoint Refactor — Applying All Five SOLID Principles

## What this is

This is not a new concept. This is a **practice exercise** where you take a deliberately messy codebase and refactor it by applying all five SOLID principles together.

The goal: prove that you can recognize violations in real code and fix them — not in isolation (one principle at a time) but all at once, the way they appear in actual projects.

---

## The scenario: an online food ordering system

You're handed a working but poorly designed food ordering system. It compiles. It runs. But it violates every SOLID principle. Your job is to refactor it without changing the external behavior.

Here is the starting code — **a single file with everything jammed together**:

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

// ---- The entire system in one place ----

type OrderSystem struct {
    orders     []Order
    menu       map[string]float64
    nextID     int
    taxRate    float64
    discounts  map[string]float64 // coupon code -> percentage
}

type Order struct {
    ID         int
    CustomerID string
    Items      []OrderItem
    Status     string
    CreatedAt  time.Time
    Total      float64
    Tax        float64
    Discount   float64
    FinalTotal float64
    CouponCode string
}

type OrderItem struct {
    Name     string
    Quantity int
    Price    float64
}

func NewOrderSystem() *OrderSystem {
    return &OrderSystem{
        menu: map[string]float64{
            "burger":  8.99,
            "pizza":   12.99,
            "salad":   7.49,
            "soda":    2.49,
            "fries":   3.99,
        },
        taxRate: 0.08,
        discounts: map[string]float64{
            "SAVE10":  0.10,
            "SAVE20":  0.20,
            "WELCOME": 0.15,
        },
    }
}

func (s *OrderSystem) PlaceOrder(customerID string, itemNames []string, quantities []int, coupon string) (*Order, error) {
    // Validate items
    if len(itemNames) != len(quantities) {
        return nil, errors.New("items and quantities must match")
    }

    if len(itemNames) == 0 {
        return nil, errors.New("order must have at least one item")
    }

    for _, name := range itemNames {
        if _, exists := s.menu[name]; !exists {
            return nil, fmt.Errorf("item %s not on menu", name)
        }
    }

    for _, qty := range quantities {
        if qty <= 0 {
            return nil, errors.New("quantity must be positive")
        }
    }

    // Build order items
    var items []OrderItem
    for i, name := range itemNames {
        items = append(items, OrderItem{
            Name:     name,
            Quantity: quantities[i],
            Price:    s.menu[name],
        })
    }

    // Calculate totals
    var total float64
    for _, item := range items {
        total += item.Price * float64(item.Quantity)
    }

    // Apply discount
    var discount float64
    if coupon != "" {
        pct, exists := s.discounts[coupon]
        if !exists {
            return nil, fmt.Errorf("invalid coupon: %s", coupon)
        }
        discount = total * pct
    }

    afterDiscount := total - discount
    tax := afterDiscount * s.taxRate
    finalTotal := afterDiscount + tax

    // Create order
    s.nextID++
    order := Order{
        ID:         s.nextID,
        CustomerID: customerID,
        Items:      items,
        Status:     "placed",
        CreatedAt:  time.Now(),
        Total:      total,
        Tax:        tax,
        Discount:   discount,
        FinalTotal: finalTotal,
        CouponCode: coupon,
    }

    s.orders = append(s.orders, order)

    // Send notification
    fmt.Printf("[EMAIL] Order #%d confirmed for customer %s. Total: $%.2f\n", order.ID, customerID, finalTotal)

    // Log the order
    fmt.Printf("[LOG] %s - Order #%d placed by %s - %d items - $%.2f\n",
        time.Now().Format(time.RFC3339), order.ID, customerID, len(items), finalTotal)

    return &order, nil
}

func (s *OrderSystem) CancelOrder(orderID int) error {
    for i, order := range s.orders {
        if order.ID == orderID {
            if order.Status == "delivered" {
                return errors.New("cannot cancel delivered order")
            }
            s.orders[i].Status = "cancelled"

            // Refund notification
            fmt.Printf("[EMAIL] Order #%d has been cancelled. Refund of $%.2f will be processed.\n",
                order.ID, order.FinalTotal)

            // Log
            fmt.Printf("[LOG] %s - Order #%d cancelled\n", time.Now().Format(time.RFC3339), orderID)

            return nil
        }
    }
    return fmt.Errorf("order %d not found", orderID)
}

func (s *OrderSystem) GetOrderStatus(orderID int) (string, error) {
    for _, order := range s.orders {
        if order.ID == orderID {
            return order.Status, nil
        }
    }
    return "", fmt.Errorf("order %d not found", orderID)
}

func (s *OrderSystem) UpdateOrderStatus(orderID int, status string) error {
    // Validate status transition
    validStatuses := map[string][]string{
        "placed":    {"preparing", "cancelled"},
        "preparing": {"ready", "cancelled"},
        "ready":     {"delivered"},
        "delivered": {},
        "cancelled": {},
    }

    for i, order := range s.orders {
        if order.ID == orderID {
            allowed, exists := validStatuses[order.Status]
            if !exists {
                return fmt.Errorf("unknown current status: %s", order.Status)
            }

            valid := false
            for _, s := range allowed {
                if s == status {
                    valid = true
                    break
                }
            }
            if !valid {
                return fmt.Errorf("cannot transition from %s to %s", order.Status, status)
            }

            s.orders[i].Status = status

            // Notify based on status
            switch status {
            case "preparing":
                fmt.Printf("[SMS] Order #%d is now being prepared!\n", orderID)
            case "ready":
                fmt.Printf("[SMS] Order #%d is ready for pickup!\n", orderID)
            case "delivered":
                fmt.Printf("[EMAIL] Order #%d has been delivered. Enjoy your meal!\n", orderID)
                fmt.Printf("[SMS] Order #%d delivered. Rate your experience!\n", orderID)
            }

            // Log
            fmt.Printf("[LOG] %s - Order #%d status changed to %s\n",
                time.Now().Format(time.RFC3339), orderID, status)

            return nil
        }
    }
    return fmt.Errorf("order %d not found", orderID)
}

func (s *OrderSystem) GenerateReport(reportType string) (string, error) {
    switch reportType {
    case "summary":
        var totalRevenue float64
        var totalOrders int
        for _, order := range s.orders {
            if order.Status != "cancelled" {
                totalRevenue += order.FinalTotal
                totalOrders++
            }
        }
        return fmt.Sprintf("Total Orders: %d, Revenue: $%.2f", totalOrders, totalRevenue), nil

    case "items":
        itemCount := make(map[string]int)
        for _, order := range s.orders {
            if order.Status != "cancelled" {
                for _, item := range order.Items {
                    itemCount[item.Name] += item.Quantity
                }
            }
        }
        result := "Item Sales:\n"
        for name, count := range itemCount {
            result += fmt.Sprintf("  %s: %d\n", name, count)
        }
        return result, nil

    default:
        return "", fmt.Errorf("unknown report type: %s", reportType)
    }
}
```

---
