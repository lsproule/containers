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
| `ordered` | [golang/go#60630][ordered] | from `jba/omap`; see [Packages vendored from personal repositories](#packages-vendored-from-personal-repositories) |
| `heap` | [golang/go#77397][heapv2] | from `jba/heap`; **separate copyright**, see below |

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
[ordered]: https://github.com/golang/go/issues/60630
[heapv2]: https://github.com/golang/go/issues/77397

## Packages vendored from personal repositories

`ordered` and `heap` did not come from the Gerrit CL. They were copied from
Jonathan Amsterdam's own repositories, which are where those two proposals are
being prototyped. They are held to the same byte-identical rule as everything
else, but their lineage is different and worth stating plainly.

### `ordered`

Copied from [github.com/jba/omap][omap] at commit `6e3701e295a8`
(2026-04-22), package `ordered`. That repository is itself a fork of
[rsc.io/omap][rscomap] "with an alternative API": the file carries both
`_OMap[K cmp.Ordered, V]`, matching rsc's original, and `Map[K, V]`, which takes
an explicit `cmp func(K, K) int`. The implementation is a treap.

This is a fork of a fork, and [#60630][ordered] is open rather than accepted, so
the import-swap promise in the README is weaker here than for `hash` or `set`:
the eventual `container/ordered` may not have this API. Copyright is
`The Go Authors` under the same BSD text as this module's own LICENSE, so no
additional licence file is required.

### `heap`

Copied from [github.com/jba/heap][jbaheap] at commit `f3aff39029a5`
(2026-02-04), tracking [#77397][heapv2].

**This package has a different copyright holder from the rest of the module.**
It is BSD 3-Clause, `Copyright (c) 2025, Jonathan Amsterdam`, and that licence
is retained verbatim at `heap/LICENSE`. The module's top-level LICENSE does not
cover it. Do not delete `heap/LICENSE`, and do not relicense these files.

Upstream `heap.go` carries no per-file licence header, unlike every other file
in this module; it has been left that way rather than adding one, since adding
a header would misstate the copyright.

Not copied: `internal/plot_build` and `internal/plot_insert` (gnuplot data and
generated PNGs), `assembly-comparison.html`, the committed `benchstat*.txt`
outputs, and both repositories' `.claude/`, `CLAUDE.md`, and `.gitignore`.

### The only edit to either package

External test files import the package under test by path. Three files —
`ordered/example_test.go`, `heap/example_test.go`, and
`heap/example_pq_test.go` — had `github.com/jba/omap/ordered` and
`github.com/jba/heap` rewritten to their paths in this module. No other line in
either package was changed, and no exported signature was touched.

[omap]: https://github.com/jba/omap
[jbaheap]: https://github.com/jba/heap
[rscomap]: https://github.com/rsc/omap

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
