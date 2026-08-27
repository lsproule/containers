// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package maphash

import "hash/maphash"

type (
	Hash = maphash.Hash
	Seed = maphash.Seed
)

// MakeSeed returns a new random seed.
func MakeSeed() Seed { return maphash.MakeSeed() }

// Comparable returns the hash of comparable value v with the given seed
// such that Comparable(s, v1) == Comparable(s, v2) if v1 == v2.
// If v != v, then the resulting hash is randomly distributed.
func Comparable[T comparable](seed Seed, v T) uint64 { return maphash.Comparable(seed, v) }

// WriteComparable adds x to the data hashed by h.
func WriteComparable[T comparable](h *Hash, x T) { maphash.WriteComparable(h, x) }

// Bytes returns the hash of b with the given seed.
//
// Bytes is equivalent to, but more convenient and efficient than:
//
//	var h Hash
//	h.SetSeed(seed)
//	h.Write(b)
//	return h.Sum64()
func Bytes(seed Seed, b []byte) uint64 { return maphash.Bytes(seed, b) }

// String returns the hash of s with the given seed.
//
// String is equivalent to, but more convenient and efficient than:
//
//	var h Hash
//	h.SetSeed(seed)
//	h.WriteString(s)
//	return h.Sum64()
func String(seed Seed, s string) uint64 { return maphash.String(seed, s) }
