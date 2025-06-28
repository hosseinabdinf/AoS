package utils

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// PolyAdd Helper for polynomial addition (coefficients in ascending power order)
func PolyAdd(a, b []int) []int {
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	res := make([]int, maxLen)
	for i := 0; i < maxLen; i++ {
		if i < len(a) {
			res[i] += a[i]
		}
		if i < len(b) {
			res[i] += b[i]
		}
	}
	return res
}

// PolyMul Helper for polynomial multiplication
func PolyMul(a, b []int) []int {
	res := make([]int, len(a)+len(b)-1)
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			res[i+j] += a[i] * b[j]
		}
	}
	return res
}

// PolyDiv Polynomial division - returns quotient and remainder
func PolyDiv(dividend, divisor []int) (quotient, remainder []int) {
	dividendCopy := append([]int{}, dividend...)
	quotient = make([]int, len(dividendCopy)-len(divisor)+1)
	for len(dividendCopy) >= len(divisor) {
		leadCoeffDiv := dividendCopy[len(dividendCopy)-1] / divisor[len(divisor)-1]
		degDiff := len(dividendCopy) - len(divisor)
		if degDiff < 0 {
			break
		}
		quotient[degDiff] = leadCoeffDiv

		// Multiply divisor by leadCoeffDiv and subtract from dividendCopy
		tmpDiv := make([]int, len(dividendCopy))
		for i := 0; i < len(divisor); i++ {
			tmpDiv[degDiff+i] = divisor[i] * leadCoeffDiv
		}
		for i := 0; i < len(dividendCopy); i++ {
			dividendCopy[i] -= tmpDiv[i]
		}

		// Remove leading zeros
		for len(dividendCopy) > 0 && dividendCopy[len(dividendCopy)-1] == 0 {
			dividendCopy = dividendCopy[:len(dividendCopy)-1]
		}
	}
	remainder = dividendCopy
	return
}

func roundSlice(in []float64) []int {
	out := make([]int, len(in))
	for i, v := range in {
		out[i] = int(math.Round(v))
	}
	return out
}

func int2base(x, base int) []int {
	digits := []int{}
	for x > 0 {
		digits = append(digits, x%base)
		x = x / base
	}
	return digits
}

func modCenter(x, m int, leftClosed bool) int {
	if leftClosed {
		return ((x + m/2) % m) - m/2
	}
	return ((x + m/2 - 1) % m) - m/2 + 1
}

func modCenterVec(x []int, m int, leftClosed bool) []int {
	out := make([]int, len(x))
	for i, v := range x {
		out[i] = modCenter(v, m, leftClosed)
	}
	return out
}

func InitPolyModulus(pm interface{}) []int {
	switch v := pm.(type) {
	case int:
		out := make([]int, v+1)
		out[0] = 1
		out[v] = 1
		return out
	case []int:
		return append([]int{}, v...)
	}
	return nil
}

func untrimSeq(poly []int, degree int) []int {
	if len(poly) < degree {
		zeros := make([]int, degree-len(poly))
		return append(poly, zeros...)
	}
	return poly
}

type QuotientRingPoly struct {
	Coef        []int
	CoefModulus int
	PolyModulus []int
	Degree      int
}

func NewQuotientRingPoly(coef []int, coefModulus int, polyModulus interface{}) *QuotientRingPoly {
	pm := InitPolyModulus(polyModulus)
	q := &QuotientRingPoly{
		Coef:        append([]int{}, coef...),
		CoefModulus: coefModulus,
		PolyModulus: pm,
		Degree:      len(pm) - 1,
	}
	q.reduce()
	return q
}

func (q *QuotientRingPoly) reduce() {
	// mod center, poly mod, extend zeros
	q.Coef = modCenterVec(q.Coef, q.CoefModulus, true)
	_, r := PolyDiv(q.Coef, q.PolyModulus)
	q.Coef = modCenterVec(r, q.CoefModulus, true)
	q.Coef = untrimSeq(q.Coef, q.Degree)
}

func (q *QuotientRingPoly) checkQRing(other *QuotientRingPoly) error {
	if q.CoefModulus != other.CoefModulus || len(q.PolyModulus) != len(other.PolyModulus) {
		return errors.New("polynomials are not in the same quotient ring")
	}
	for i := range q.PolyModulus {
		if q.PolyModulus[i] != other.PolyModulus[i] {
			return errors.New("polynomials are not in the same quotient ring")
		}
	}
	return nil
}

// Neg Negation
func (q *QuotientRingPoly) Neg() *QuotientRingPoly {
	neg := make([]int, len(q.Coef))
	for i, v := range q.Coef {
		neg[i] = -v
	}
	return NewQuotientRingPoly(neg, q.CoefModulus, q.PolyModulus)
}

// Add Addition
func (q *QuotientRingPoly) Add(other interface{}) *QuotientRingPoly {
	switch v := other.(type) {
	case int:
		coef := append([]int{}, q.Coef...)
		coef[0] += v
		return NewQuotientRingPoly(coef, q.CoefModulus, q.PolyModulus)
	case *QuotientRingPoly:
		_ = q.checkQRing(v)
		coef := PolyAdd(q.Coef, v.Coef)
		return NewQuotientRingPoly(coef, q.CoefModulus, q.PolyModulus)
	}
	return nil
}

// Sub Subtraction
func (q *QuotientRingPoly) Sub(other interface{}) *QuotientRingPoly {
	return q.Add(other.(*QuotientRingPoly).Neg())
}

// Mul Multiplication
func (q *QuotientRingPoly) Mul(other interface{}) *QuotientRingPoly {
	switch v := other.(type) {
	case int:
		coef := make([]int, len(q.Coef))
		for i := range coef {
			coef[i] = q.Coef[i] * v
		}
		return NewQuotientRingPoly(coef, q.CoefModulus, q.PolyModulus)
	case *QuotientRingPoly:
		_ = q.checkQRing(v)
		coef := PolyMul(q.Coef, v.Coef)
		return NewQuotientRingPoly(coef, q.CoefModulus, q.PolyModulus)
	}
	return nil
}

// Div Floor division
func (q *QuotientRingPoly) Div(other interface{}) *QuotientRingPoly {
	switch v := other.(type) {
	case int:
		coef := make([]int, len(q.Coef))
		for i := range coef {
			coef[i] = q.Coef[i] / v
		}
		return NewQuotientRingPoly(coef, q.CoefModulus, q.PolyModulus)
	case *QuotientRingPoly:
		_ = q.checkQRing(v)
		qpoly, _ := PolyDiv(q.Coef, v.Coef)
		return NewQuotientRingPoly(qpoly, q.CoefModulus, q.PolyModulus)
	}
	return nil
}

// Mod Modulo
func (q *QuotientRingPoly) Mod(other interface{}) *QuotientRingPoly {
	switch v := other.(type) {
	case int:
		coef := make([]int, len(q.Coef))
		for i := range coef {
			coef[i] = q.Coef[i] % v
		}
		return NewQuotientRingPoly(coef, q.CoefModulus, q.PolyModulus)
	case *QuotientRingPoly:
		_ = q.checkQRing(v)
		_, r := PolyDiv(q.Coef, v.Coef)
		return NewQuotientRingPoly(r, q.CoefModulus, q.PolyModulus)
	}
	return nil
}

func (q *QuotientRingPoly) String() string {
	return fmt.Sprintf("%v, %d, %v", q.Coef, q.CoefModulus, q.PolyModulus)
}

// Helper constructors
func unitPoly(coefModulus int, polyModulus interface{}) *QuotientRingPoly {
	pm := InitPolyModulus(polyModulus)
	size := len(pm) - 1
	coef := make([]int, size)
	for i := range coef {
		coef[i] = 1
	}
	return NewQuotientRingPoly(coef, coefModulus, pm)
}

func zeroPoly(coefModulus int, polyModulus interface{}) *QuotientRingPoly {
	pm := InitPolyModulus(polyModulus)
	size := len(pm) - 1
	coef := make([]int, size)
	return NewQuotientRingPoly(coef, coefModulus, pm)
}

func cstPoly(k int, poly *QuotientRingPoly, coefModulus int, polyModulus interface{}) *QuotientRingPoly {
	coef := make([]int, len(poly.Coef))
	for i := range coef {
		coef[i] = k * poly.Coef[i]
	}
	return NewQuotientRingPoly(coef, coefModulus, polyModulus)
}

func RandomTernaryPoly(coefModulus int, polyModulus interface{}) *QuotientRingPoly {
	pm := InitPolyModulus(polyModulus)
	size := len(pm) - 1
	coef := make([]int, size)
	rand.Seed(time.Now().UnixNano())
	for i := range coef {
		r := rand.Float64()
		switch {
		case r < 0.25:
			coef[i] = -1
		case r < 0.75:
			coef[i] = 0
		default:
			coef[i] = 1
		}
	}
	return NewQuotientRingPoly(coef, coefModulus, pm)
}

func RandomUniformVector(size, B int) []int {
	vec := make([]int, size)
	rand.Seed(time.Now().UnixNano())
	for i := range vec {
		vec[i] = rand.Intn(B)
	}
	return vec
}

func RandomUniformPoly(coefModulus int, polyModulus interface{}, high int) *QuotientRingPoly {
	pm := InitPolyModulus(polyModulus)
	size := len(pm) - 1
	if high == 0 {
		high = coefModulus - 1
	}
	coef := make([]int, size)
	rand.Seed(time.Now().UnixNano())
	for i := range coef {
		coef[i] = rand.Intn(high)
	}
	return NewQuotientRingPoly(coef, coefModulus, pm)
}

func RandomNormalPoly(coefModulus int, polyModulus interface{}, mu, std float64) *QuotientRingPoly {
	if mu == 0 && std == 0 {
		mu = 0
		std = 3.8
	}
	pm := InitPolyModulus(polyModulus)
	size := len(pm) - 1
	coef := make([]int, size)
	rand.Seed(time.Now().UnixNano())
	for i := range coef {
		coef[i] = int(math.Round(rand.NormFloat64()*std + mu))
	}
	return NewQuotientRingPoly(coef, coefModulus, pm)
}
