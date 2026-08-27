# Provenance

Where the code in this module came from, and every way it differs from
upstream. If you want to know *why* a line looks the way it does, this is the
file to read; the package documentation on
[pkg.go.dev](https://pkg.go.dev/github.com/lsproule/containers) describes what
the code *does*.

## Upstream sources

| Package | Proposal | Notes |
|---|---|---|
| `hash` (`Map`) | [golang/go#69559][hashmap] | |
| `hash` (`Set`) | [golang/go#80584][hashset] | |
| `set` | — | part of the [#80590][umbrella] stack |
| `mapset` | [golang/go#77052][mapset] | |
| `maphash.Hasher` | [golang/go#70471][h] | landing in Go 1.27 |

[golang/go#80590][umbrella] is the umbrella issue tracking the whole
`container/...` effort. The code here was extracted from Gerrit
[CL 741160][cl] patchset 21 (`container/hash: Set`), which carries the entire
stack in its tree.

[umbrella]: https://github.com/golang/go/issues/80590
[hashset]: https://github.com/golang/go/issues/80584
[hashmap]: https://github.com/golang/go/issues/69559
[mapset]: https://github.com/golang/go/issues/77052
[h]: https://github.com/golang/go/issues/70471
[cl]: https://go-review.googlesource.com/c/go/+/741160

## What the backport changes

Four upstream dependencies do not exist in Go 1.26. Each is vendored; **no
exported signature in `hash`, `set`, or `mapset` was altered**, so the code
matches upstream and will diff cleanly against future patchsets.

1. **`maphash.Hasher` / `ComparableHasher`** (Go 1.27, [#70471][h]) —
   `maphash/hasher.go` is copied verbatim. `maphash/maphash.go` re-exports the
   rest of the surface used, with `Hash` and `Seed` as **type aliases** for the
   stdlib types, so these hashers interoperate with `hash/maphash` with no
   conversions. On Go 1.27+, delete this package and rewrite the imports back
   to `hash/maphash`.

2. **`iter.Seq.Every` / `.Some`** (unmerged) — upstream adds these as *methods*
   on `iter.Seq`, which cannot be done from outside the standard library.
   `internal/iterx` provides them as free functions instead: `seq.Every(f)`
   becomes `iterx.Every(seq, f)`. Three call sites; exported signatures still
   use the real `iter.Seq`.

3. **`maps.Identical`** (unmerged) — copied verbatim to `internal/mapsx`.

4. **`internal/fmtsort`** — vendored, in the CL's version, which adds an
   exported `Compare(a, b any)`.

## Upstream defects found

CL 741160 patchset 21 adds exported `Compare(a, b any)` to
`internal/fmtsort/sort.go` while leaving the older test-only
`Compare(a, b reflect.Value)` in `export_test.go`. They collide, so
`go test internal/fmtsort` does not build upstream as of that patchset. Here
the test-only helper is renamed `CompareValues`, with its one caller updated.

Also note `iter.Seq2.Every` upstream initialises `every := false` and sets it
`true` on the first *failing* entry — inverted relative to `Seq.Every` and to
its own doc comment. `iterx.Every2` implements the documented behaviour. It is
unused by these packages either way.
