package main

import (
	"fmt"

	"github.com/lsproule/containers/mapset"
)

type featureFlags map[string]bool

func enabled(f featureFlags) []string {
	var out []string
	for name := range mapset.All(f) {
		out = append(out, name)
	}
	return out
}

func main() {
	legacy := map[string]struct{}{"read": {}, "write": {}}
	flags := featureFlags{"write": true, "admin": true}

	fmt.Println("legacy                          =", mapset.String(legacy))
	fmt.Println("flags                           =", mapset.String(flags))
	fmt.Println("Union(legacy, flags)            =", mapset.String(mapset.Union(legacy, flags)))
	fmt.Println("Intersection(legacy, flags)     =", mapset.String(mapset.Intersection(legacy, flags)))
	fmt.Println("Difference(flags, legacy)       =", mapset.String(mapset.Difference(flags, legacy)))
	fmt.Println("Intersects(legacy, Of(\"write\")) =", mapset.Intersects(legacy, mapset.Of("write")))
	fmt.Println("Contains(flags, \"admin\")        =", mapset.Contains(flags, "admin"))

	mapset.Insert(legacy, "delete")
	mapset.DeleteAll(legacy, mapset.All(mapset.Of("read")))
	fmt.Println("legacy after insert/delete      =", mapset.String(legacy))

	fmt.Println("len(enabled(flags))             =", len(enabled(flags)))
}
