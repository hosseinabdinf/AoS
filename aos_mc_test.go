package AoS

import (
	"AoS/configs"
	"AoS/utils"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
	"testing"
)

func TestMultiClient(t *testing.T) {
	logger := utils.NewLogger(DEBUG)

	parametersLiteral := configs.BGVParamsN12QP109
	params, err := bgv.NewParametersFromLiteral(parametersLiteral)
	utils.HandleError(err)
	logger.PrintBgvParams(params)

	myData := utils.GenRandomIntData(params.N())
	logger.PrintSummarizedVector("data", myData, 10)

	x := ring.NewPoly(params.N(), params.MaxLevel())
	utils.Uint64ToPoly(myData, x)
	logger.PrintSummarizedPoly("x", x, len(x.Coeffs), 10)

	v := params.RingQ().NewPoly()
	utils.One(v)
	logger.PrintSummarizedPoly("v", v, len(v.Coeffs), 10)

	aos := NewMultiClintAoS(params, 100)
	sk, pk, kAL, alpha := aos.Setup()
	ctx := aos.Encrypt(pk[0], x, alpha)
	dkv := aos.KeyDer(sk, kAL, x)
	aos.Decrypt(dkv, x, ctx)

	tks := aos.TokGen(sk[0], alpha)
	aos.Update(tks, ctx)
}
