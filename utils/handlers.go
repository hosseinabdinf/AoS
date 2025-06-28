package utils

import (
	"fmt"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/utils/sampling"
	"math/big"
	"strings"
)

// HandleError checks the error and throws a panic if the error isn't nil
func HandleError(err error) {
	if err != nil {
		fmt.Printf("|-> Error: %s\n", err.Error())
		panic("=== Panic\n ")
	}
}

func Uint64ToPoly(data []uint64, poly ring.Poly) {
	if len(data) > poly.N() {
		panic("The data len is bigger than the number of slots in polynomial!")
	}
	for i, el := range data {
		poly.Coeffs[0][i] = el
	}
}

// Uint64ToHex converts a vector of uint64 elements to hexadecimal values
// and print them
func Uint64ToHex(data []uint64) {
	hexData := make([]string, len(data))
	for i, v := range data {
		hexData[i] = fmt.Sprintf("%#x", v)
	}
	fmt.Println(hexData)
}

// ByteToHexMod converts a vector of byte elements to hexadecimal values
// with respect to a modulus, and print them
func ByteToHexMod(data []byte, modulus uint64) string {
	// Convert bytes to uint64 and take modulus
	result := make([]uint64, len(data)/8)
	for i := 0; i < len(data)/8; i++ {
		result[i] = uint64(data[i*8]) |
			uint64(data[i*8+1])<<8 |
			uint64(data[i*8+2])<<16 |
			uint64(data[i*8+3])<<24 |
			uint64(data[i*8+4])<<32 |
			uint64(data[i*8+5])<<40 |
			uint64(data[i*8+6])<<48 |
			uint64(data[i*8+7])<<56

		result[i] %= modulus
	}

	// Convert uint64 to hexadecimal string
	hexValues := make([]string, len(result))
	for i, v := range result {
		hexValues[i] = fmt.Sprintf("%#x", v)
	}

	// Join hexadecimal values into a string
	return strings.Join(hexValues, ", ")
}

// CenteredReducePoly reduces the coefficients of poly to (-q/2, q/2]
func CenteredReducePoly(poly ring.Poly, q []uint64) {
	//N := len(poly.Coeffs)
	//qHalf := q >> 1
	//for i := 0; i < N; i++ {
	//	for j := range poly.Coeffs[i] {
	//		coeff := poly.Coeffs[i][j]
	//		if coeff > qHalf {
	//			poly.Coeffs[i][j] = coeff - q
	//		}
	//		// else: already in [0, q/2]
	//		// Now poly.Coeffs[i][j] ∈ (-q/2, q/2]
	//	}
	//}

	for j, qi := range q {
		for k := range poly.Coeffs[j] {
			coeff := poly.Coeffs[j][k]
			qHalf := qi >> 1
			if coeff > qHalf {
				poly.Coeffs[j][k] = coeff - qi
			}
		}
	}
}

func GenRandomIntData(numEl int) []uint64 {
	data := make([]uint64, numEl)
	for i := 0; i < numEl; i++ {
		data[i] = sampling.RandInt(big.NewInt(int64(10))).Uint64()
	}
	return data
}

// One sets all the coefficients of the polynomial to 1
func One(p ring.Poly) {
	//for i := 0; i < len(p.Coeffs); i++ {
	for i := 0; i < 1; i++ {
		for j := 0; j < len(p.Coeffs[i]); j++ {
			p.Coeffs[i][j] = 1
		}
	}
}
