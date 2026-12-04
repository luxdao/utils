// Copyright (C) 2019-2025, Lux Industries, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package utils

import (
	"lux.network/atomic"
)

// Atomic is a re-export from the standalone atomic module for backward compatibility.
// Use lux.network/atomic directly for new code.
type Atomic[T any] = atomic.Atomic[T]

// NewAtomic creates a new Atomic with the given initial value.
// Use lux.network/atomic.NewAtomic directly for new code.
func NewAtomic[T any](value T) *Atomic[T] {
	return atomic.NewAtomic(value)
}
