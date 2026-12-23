# Library Management System

## Problem

Design a Library Management System where a library can manage its book catalog and members. Members register with a membership plan and can borrow and return books. The system enforces borrowing limits, tracks due dates, and calculates fees for membership and late returns.

---

## Functional Requirements

1. **Create a library** — a library has a book catalog, a list of members, and a late fine rate.
2. **Book section** — add and remove books from the library catalog; track stock and how many copies are currently borrowed.
3. **Membership model** — customers must register as members before they can borrow books.
4. **Borrow and return** — only active members can borrow or return books.
5. **Membership fee** — members are on a plan (Basic / Pro / Ultra) and pay a monthly fee based on their plan.
6. **Borrow limit** — each plan defines a maximum number of books a member can borrow at a time.
7. **Due date** — each borrowed book has a due date (14 days from borrow date).
8. **Late fine** — returning a book after the due date incurs a per-day fine; the fine rate is set at the library level and is the same for all books.

