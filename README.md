# containers

Go needs more containers and data structures than it has. This module is where
they get built and used before they land in the language.

The goal is that landing is a non-event for you. When a type ships in the
standard library, adopting the real one should be a change of import path and
nothing else:

```diff
-import "github.com/lsproule/containers/set"
+import "container/set"
```

Your code does not change. Not the type names, not the method signatures, not
the semantics. That is the promise this module is organised around, and it is
why the code here is kept byte-identical to upstream rather than improved,
renamed, or made more convenient. Where we must deviate to build on an older Go
version, the deviation is confined to an internal shim and documented in
[PROVENANCE.md](PROVENANCE.md).

Nothing here is hypothetical: the types are `go get`-able and work on the Go
version you are pinned to. That is the whole point. A container that has been
written, used, and complained about by real developers is one that can go into
the standard library with confidence. One that has only ever existed in a
proposal document goes in half baked, and stays that way forever.

So: use these, and tell us what is wrong with them. A bad name or an awkward
signature can still be fixed here. It cannot be fixed once it ships in Go.

## The deal

This module will eventually reflect exactly what is in the standard library.
When upstream changes, we change to match — which means the API breaks. We are
choosing that over being stable and wrong, because every break here is a break
you would otherwise have taken at the import swap, all at once.

What we do promise: breakage is never gratuitous, it is always tied to an
upstream change, and you choose how much of it you are exposed to.

| Branch | What it is | Guarantees |
|---|---|---|
| `experimental` | Absolute chaos. New ideas, half-formed APIs, things not yet proposed. | None. Anything can change or vanish between commits. |
| `stable` | Types whose proposal is written and whose interfaces have settled, after surviving `experimental`. | Changes only if the proposal changes materially. This is what we believe will actually land in Go. |

Releases are tagged. If you need a frozen API, pin to a tag rather than
tracking a branch.

## Go version support

If a type lands in Go 1.27 or 1.28 and you are on 1.26, you should still be
able to use it, and drop the shim later without touching your call sites. Where
upstream depends on a newer standard library, we vendor a shim and leave the
container code byte-identical to upstream. Shims are marked as such and say
what to replace them with once you are on a Go version that has the real thing.

Currently targets Go 1.26.

## Packages

| Package | Contents |
|---|---|
| `hash` | `Map[K,V]`, `Set[E]` — hash-table map/set driven by a `maphash.Hasher` |
| `set` | `Set[E]` — canonical representation for map-based sets |
| `mapset` | helpers for sets represented as `map[E]struct{}` |
| `maphash` | Go 1.27 `Hasher`/`ComparableHasher`, backported for Go 1.26 |
| `ordered` | `Map[K,V]` — treap-based ordered map, iterable in key order and over ranges |
| `heap` | `Heap[T]` — generic min-heap, tracking `container/heap/v2` |

API documentation lives with the code, and on
[pkg.go.dev](https://pkg.go.dev/github.com/lsproule/containers).

## Examples

`set.Set[E]` is the type most code wants — a set that is transparently a
`map[E]struct{}`, so it still ranges like a map:

```go
x := set.Set[string](set.Of("go", "rust", "zig"))
y := set.Set[string](set.Of("zig", "odin"))

fmt.Println(x.Union(y))        // {go, odin, rust, zig}
fmt.Println(x.Intersection(y)) // {zig}
fmt.Println(x.Difference(y))   // {go, rust}

for elem := range x.Intersection(y) {
    fmt.Println(elem) // zig
}
```

`mapset` operates on sets you already have, without converting them:

```go
legacy := map[string]struct{}{"read": {}, "write": {}}
flags := map[string]bool{"write": true, "admin": true}

fmt.Println(mapset.String(mapset.Union(legacy, flags))) // {admin, read, write}
fmt.Println(mapset.Contains(flags, "admin"))            // true
```

`ordered.Map` keeps keys in sorted order and can iterate any subsequence of
them, which a Go map cannot do at all:

```go
m := ordered.NewMap[string, int](strings.Compare)
m.Set("b", 2)
m.Set("a", 1)
m.Set("c", 3)

for k, v := range m.From("a").To("b").All() {
    fmt.Println(k, v) // a 1, then b 2
}
```

`hash.Map` and `hash.Set` take a `maphash.Hasher`, so you choose the hash
function and the equivalence relation. That buys two things Go's built-in map
cannot do: keys that are not comparable, and an equality that is not `==`.

```go
m := hash.NewMap[*big.Int, string](bigIntHasher{})
m.Set(big.NewInt(255), "0xff")

v, ok := m.Get(new(big.Int).SetInt64(255)) // a different pointer...
fmt.Println(v, ok)                         // 0xff true — same entry
```

Full runnable versions of all of these are in **[examples/](examples)**:

```
go run ./examples/set
go run ./examples/mapset
go run ./examples/hash-set
go run ./examples/hash-map
```

## Where these changes came from

Which proposal each package tracks, every deviation from upstream and why, and
the upstream defects found along the way: **[PROVENANCE.md](PROVENANCE.md)**.

Most of the code is extracted from
[CL 741160](https://go-review.googlesource.com/c/go/+/741160) patchset 21,
under [golang/go#80590](https://github.com/golang/go/issues/80590).

`ordered` and `heap` come instead from Jonathan Amsterdam's prototype
repositories, where those two proposals are being worked out:

- [github.com/jba/omap](https://github.com/jba/omap) →
  [#60630](https://github.com/golang/go/issues/60630), tree-based
  `ordered.Map`/`Set`
- [github.com/jba/heap](https://github.com/jba/heap) →
  [#77397](https://github.com/golang/go/issues/77397), `container/heap/v2`

`heap` is BSD 3-Clause, copyright Jonathan Amsterdam, and keeps its own
`heap/LICENSE`; the rest of this module is under the Go Authors licence at
[LICENSE](LICENSE).

> These APIs are **unaccepted proposals**. They will change. Do not depend on
> them from anything you cannot cheaply update.

## Status

Builds, vets, and tests clean under `go1.26.1`, including `-race`.

```
go build ./...
go vet ./...
go test -race ./...
```

## License

BSD-style, matching upstream Go. See [LICENSE](LICENSE).
