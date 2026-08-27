package main

import (
	"fmt"
	"math/big"

	"github.com/lsproule/containers/hash"
	"github.com/lsproule/containers/maphash"
)

type bigIntHasher struct{}

var _ maphash.Hasher[*big.Int] = bigIntHasher{}

func (bigIntHasher) Hash(h *maphash.Hash, b *big.Int) {
	maphash.WriteComparable(h, b.Sign())
	for _, word := range b.Bits() {
		maphash.WriteComparable(h, word)
	}
}

func (bigIntHasher) Equal(x, y *big.Int) bool {
	return x.Cmp(y) == 0
}

func main() {
	m := hash.NewMap[*big.Int, string](bigIntHasher{})

	m.Set(big.NewInt(255), "0xff")
	m.Set(big.NewInt(1<<20), "1Mi")

	lookup := new(big.Int).SetInt64(255)
	value, ok := m.Get(lookup)
	fmt.Printf("Get(%v) -> %q, %t\n", lookup, value, ok)
	fmt.Println("(a distinct pointer with an equal value hits the same entry)")

	prev, grew := m.Set(new(big.Int).SetInt64(255), "two hundred fifty-five")
	fmt.Printf("Set(255) -> prev=%q, sizeIncreased=%t\n", prev, grew)

	fmt.Println()
	fmt.Println("Len()   =", m.Len())
	fmt.Println("String()=", m)

	for k, v := range m.All() {
		fmt.Printf("  %-8v %s\n", k, v)
	}

	deleted, ok := m.Delete(big.NewInt(1 << 20))
	fmt.Printf("Delete(1<<20) -> %q, %t\n", deleted, ok)
	fmt.Println("Len()   =", m.Len())
}
