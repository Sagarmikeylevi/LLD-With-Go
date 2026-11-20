# Interview Framework Cheatsheet

## The process (apply to every problem)

1. **Actors** — who uses this system? what can each actor do?
2. **Scope** — confirm 2-3 core flows, explicitly state what's out of scope
3. **Constraints** — scale, concurrency, special rules
4. **Entities** — nouns from requirements become structs; verbs become methods
5. **Interfaces** — define behaviour contracts before implementations
6. **Tradeoffs** — justify decisions at the end: why this pattern, what breaks at scale
