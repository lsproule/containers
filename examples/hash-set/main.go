package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lsproule/containers/hash"
	"github.com/lsproule/containers/maphash"
)

type caseInsensitive struct{}

var _ maphash.Hasher[string] = caseInsensitive{}

func (caseInsensitive) Hash(h *maphash.Hash, s string) {
	var buf [utf8.UTFMax]byte
	for _, r := range s {
		n := utf8.EncodeRune(buf[:], unicode.ToLower(r))
		h.Write(buf[:n])
	}
}

func (caseInsensitive) Equal(x, y string) bool {
	return strings.EqualFold(x, y)
}

func main() {
	tags := hash.NewSet[string](caseInsensitive{})
	for _, tag := range []string{"Go", "Generics", "GO", "go"} {
		inserted := tags.Insert(tag)
		fmt.Printf("Insert(%-10s) -> %t\n", fmt.Sprintf("%q", tag), inserted)
	}

	fmt.Println()
	fmt.Println("Len()               =", tags.Len())
	fmt.Println("Contains(\"gO\")      =", tags.Contains("gO"))
	fmt.Println("elements            =", slices.Sorted(tags.All()))

	other := hash.NewSet[string](caseInsensitive{})
	other.InsertAll(slices.Values([]string{"GENERICS", "iterators"}))

	fmt.Println("Intersection        =", tags.Intersection(other))
	fmt.Println("Difference          =", tags.Difference(other))
	fmt.Println("Intersects          =", tags.Intersects(other))
}
