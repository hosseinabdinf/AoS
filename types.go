package AoS

import "github.com/tuneinsight/lattigo/v6/ring"

type PublicKey struct {
	b, a ring.Poly
}

type Ciphertext struct {
	c1, c2 ring.Poly
}
