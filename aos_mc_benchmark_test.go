package AoS

import (
	"AoS/configs"
	"AoS/utils"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
	"testing"
)

func BenchmarkAoSMc(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping benchmark in short mode.")
	}

	numSamples := 1000

	parametersLiteral := configs.BGVParamsN15QP880
	params, err := bgv.NewParametersFromLiteral(parametersLiteral)
	utils.HandleError(err)

	myData := utils.GenRandomIntData(params.N())

	x := ring.NewPoly(params.N(), params.MaxLevel())
	utils.Uint64ToPoly(myData, x)

	v := params.RingQ().NewPoly()
	utils.One(v)

	aos := NewMultiClintAoS(params, numSamples)

	var sks, tks, dks []ring.Poly
	var alpha, kAL ring.Poly
	var pks []PublicKey
	var ctx Ciphertext

	for i := 0; i < b.N; i++ {
		b.Run("Setup", func(b *testing.B) {
			b.ResetTimer()
			sks, pks, kAL, alpha = aos.Setup()
		})
		b.Run("Encrypt", func(b *testing.B) {
			b.ResetTimer()
			ctx = aos.Encrypt(pks[0], x, alpha)
		})
		b.Run("KeyDer", func(b *testing.B) {
			b.ResetTimer()
			dks = aos.KeyDer(sks, kAL, x)
		})
		b.Run("Decrypt", func(b *testing.B) {
			b.ResetTimer()
			aos.Decrypt(dks, x, ctx)
		})

		b.Run("TokGen", func(b *testing.B) {
			b.ResetTimer()
			tks = aos.TokGen(sks[0], alpha)
		})

		b.Run("Update", func(b *testing.B) {
			b.ResetTimer()
			aos.Update(tks, ctx)
		})
	}
}
