# Library Management System

## Problem

Design a Library Management System where a library can manage its book catalog and members. Members register with a membership plan and can borrow and return books. The system enforces borrowing limits, tracks due dates, and calculates fees for membership and late returns.

---

## Functional Requirements

1. Create a library with a configurable late fine rate.
2. Add books to the library catalog; each book can have multiple copies.
3. Search for a book by title and author.
4. Register a member with a subscription plan (Basic / Pro / Ultra).
5. A member can borrow and return books.
6. Each borrowed book has a due date of 14 days.
7. Late returns incur a per-day fine at the library's fine rate.
8. Cancel and renew a membership.

---

## Non-Functional Requirements

1. The system should handle concurrent borrow and return operations safely.

