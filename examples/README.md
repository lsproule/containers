# examples

Runnable programs, one per package. Each prints what it does, so the output is
the explanation.

```
go run ./examples/set
go run ./examples/mapset
go run ./examples/hash-set
go run ./examples/hash-map
```

| Directory | Shows |
|---|---|
| [`set`](set) | `set.Set[E]` — the recommended set type for new code: union, intersection, difference, ranging |
| [`mapset`](mapset) | operating on sets you already have as `map[K]struct{}` or `map[K]bool`, including a named map type |
| [`hash-set`](hash-set) | `hash.Set[E]` with a custom `maphash.Hasher` — a case-insensitive string set |
| [`hash-map`](hash-map) | `hash.Map[K,V]` keyed by `*big.Int`, a type Go's built-in map cannot key by value |

These are the interfaces we want feedback on. If something reads badly here, it
will read badly in the standard library — say so.
