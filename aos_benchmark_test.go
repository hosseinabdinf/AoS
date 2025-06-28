package AoS

import (
	"AoS/configs"
	"AoS/utils"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
	"testing"
)

func BenchmarkAoS(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping benchmark in short mode.")
	}

	logger := utils.NewLogger(DEBUG)

	parametersLiteral := configs.BGVParamsN12QP109
	params, err := bgv.NewParametersFromLiteral(parametersLiteral)
	utils.HandleError(err)
	logger.PrintBgvParams(params)

	myData := utils.GenRandomIntData(params.N())

	x := ring.NewPoly(params.N(), params.MaxLevel())
	utils.Uint64ToPoly(myData, x)

	v := params.RingQ().NewPoly()
	//utils.One(v)
	v.Copy(x)

	aos := NewAoS(params, 100)
	var sk, alpha, dk ring.Poly
	var pk PublicKey
	var ctx Ciphertext
	for i := 0; i < b.N; i++ {
		b.Run("Setup", func(b *testing.B) {
			b.ResetTimer()
			sk, pk, alpha = aos.Setup()
		})
		b.Run("Encrypt", func(b *testing.B) {
			b.ResetTimer()
			ctx = aos.Encrypt(x, pk, alpha)
		})
		b.Run("KeyDer", func(b *testing.B) {
			b.ResetTimer()
			dk = aos.KeyDer(sk, pk, alpha, v)
		})
		b.Run("Decrypt", func(b *testing.B) {
			b.ResetTimer()
			aos.Decrypt(ctx, dk, v)
		})
	}
}
