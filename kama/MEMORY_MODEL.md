# KAMA memory model

## Current repository decision

The repository has already decided the broad memory model; KAMA extends it
without redefining it:

- no tracing garbage collector in the initial architecture;
- containers are runtime-managed on the C23 path;
- `free(p)` is a managed no-op, not real deallocation (`TestPhaseV1244E_`);
- the native path uses a compile-time-bounded bump arena;
- ownership, move, linear-use, borrowing and exhaustiveness are compiler facts
  enforced on both engines (`TestPhaseV1244*`).

## Storage categories KAMA must distinguish

| Category | Eligibility rule | Current native form |
|---|---|---|
| stack | non-escaping, scope-bound local | frame slot |
| heap | explicitly allocated or escaping value | arena / managed C23 heap |
| arena | compile-time-bounded, bulk-reclaimed region | static bump arena |
| region | nested lifetime with explicit invalidation | not yet native |
| RC box | shared ownership requiring deterministic release | C23 generated runtime only |
| weak ref | non-owning observation of an RC box | C23 generated runtime only |

## Rules KAMA must preserve

1. No reference may outlive its storage.
2. A moved binding cannot be read or moved again.
3. Linear bindings are consumed exactly once.
4. An exclusive borrow excludes all other live borrows and direct reads.
5. Destruction must be exactly once where destruction exists.
6. Allocation strategy changes never silently change ownership semantics.
7. Unsupported native behavior must be refused by name, never routed to Go or
   C silently.

Slice 1 does not add a new runtime. It records the model and qualifies the
ownership/borrowing subset the compiler already implements.
