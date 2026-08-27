// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package iterx

import "iter"

// Every reports whether f(v) is true for every element in seq.
// It stops at the first element where f returns false.
func Every[V any](seq iter.Seq[V], f func(V) bool) bool {
	every := true
	seq(func(v V) bool {
		if !f(v) {
			every = false
			return false
		}
		return true
	})
	return every
}

// Some reports whether f(v) is true for some element in seq.
// It stops at the first element where f returns true.
func Some[V any](seq iter.Seq[V], f func(V) bool) bool {
	some := false
	seq(func(v V) bool {
		if f(v) {
			some = true
			return false
		}
		return true
	})
	return some
}

// Every2 reports whether f(k, v) is true for every entry in seq.
// It stops at the first entry where f returns false.
func Every2[K, V any](seq iter.Seq2[K, V], f func(K, V) bool) bool {
	every := true
	seq(func(k K, v V) bool {
		if !f(k, v) {
			every = false
			return false
		}
		return true
	})
	return every
}

// Some2 reports whether f(k, v) is true for some entry in seq.
// It stops at the first entry where f returns true.
func Some2[K, V any](seq iter.Seq2[K, V], f func(K, V) bool) bool {
	some := false
	seq(func(k K, v V) bool {
		if f(k, v) {
			some = true
			return false
		}
		return true
	})
	return some
}
