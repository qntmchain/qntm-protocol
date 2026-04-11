// Package subtle provides constant-time comparison helpers for PQC key material.
//
// All equality checks on signatures, public keys, and shared secrets must go
// through this package. Branching on key material enables timing side-channels
// that can leak private key bits.
package subtle

import "crypto/subtle"

// Equal reports whether a and b are equal without leaking timing information.
// Use for signature verification results, shared secret comparison, and any
// comparison of security-sensitive byte slices.
func Equal(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}

// EqualLen reports whether len(a) == expected in constant time.
// Use before comparing key/signature lengths to avoid length oracles.
func EqualLen(a []byte, expected int) bool {
	return subtle.ConstantTimeEq(int32(len(a)), int32(expected)) == 1
}
