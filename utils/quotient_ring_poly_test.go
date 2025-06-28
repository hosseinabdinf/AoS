package utils

import (
	"fmt"
	"testing"
)

func TestQuotientRingPoly(t *testing.T) {
	p := NewQuotientRingPoly([]int{1, 2, 3}, 7, 3)
	fmt.Println(p)
	q := RandomTernaryPoly(7, 3)
	fmt.Println(q)
}
