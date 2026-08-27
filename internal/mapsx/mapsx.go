// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mapsx

import "unsafe"

// Identical reports whether two maps refer to the same data structure.
//
// Beware that some shortcuts based on Identical(x, y) may have surprising
// behavior for maps containing floating-point NaNs, since NaN != NaN.
// For example, the early return in the union function below causes
// the result of union(s, s), where s is Set{NaN: {}}, to have only
// one element instead of two.
//
//	type Set = map[float64]struct{}
//
//	// union returns the union of two sets.
//	func union(x, y Set) Set {
//		if Identical(x, y) {
//			return x
//		}
//		z := make(Set)
//		Copy(z, x)
//		Copy(z, y)
//		return z
//	}
func Identical[MX ~map[K]VX, MY ~map[K]VY, K comparable, VX, VY any](x MX, y MY) bool {
	// Maps in Go are references yet the core language
	// provides no safe way to ask whether they alias.
	type pointer = unsafe.Pointer
	return *(*pointer)(pointer(&x)) == *(*pointer)(pointer(&y))
}
