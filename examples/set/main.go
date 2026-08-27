package main

import (
	"fmt"
	"slices"

	"github.com/lsproule/containers/set"
)

func main() {
	x := set.Set[string](set.Of("go", "rust", "zig"))
	y := set.Set[string](set.Of("zig", "odin"))

	fmt.Println("x                       =", x)
	fmt.Println("y                       =", y)
	fmt.Println("x.Union(y)              =", x.Union(y))
	fmt.Println("x.Intersection(y)       =", x.Intersection(y))
	fmt.Println("x.Difference(y)         =", x.Difference(y))
	fmt.Println("x.SymmetricDifference(y)=", x.SymmetricDifference(y))
	fmt.Println("x.Intersects(y)         =", x.Intersects(y))
	fmt.Println("x.Contains(\"go\")        =", x.Contains("go"))
	fmt.Println("x.Len()                 =", x.Len())

	elems := slices.Sorted(x.All())
	fmt.Println("sorted elements         =", elems)

	z := x.Clone()
	z.UnionWith(y)
	z.DeleteFunc(func(s string) bool { return len(s) > 3 })
	fmt.Println("z                       =", z)

	for elem := range x.Intersection(y) {
		fmt.Println("in both                 =", elem)
	}
}
