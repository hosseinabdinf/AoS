package AoS

import (
	"AoS/configs"
	"AoS/utils"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
	"testing"
)

func TestAoS(t *testing.T) {
	logger := utils.NewLogger(DEBUG)

	parametersLiteral := configs.BGVParamsN12QP109
	params, err := bgv.NewParametersFromLiteral(parametersLiteral)
	utils.HandleError(err)
	logger.PrintBgvParams(params)

	myData := utils.GenRandomIntData(params.N())
	logger.PrintSummarizedVector("data", myData, numEl2Show)

	x := ring.NewPoly(params.N(), params.MaxLevel())
	utils.Uint64ToPoly(myData, x)
	logger.PrintSummarizedPoly("x", x, len(x.Coeffs), numEl2Show)

	v := params.RingQ().NewPoly()
	//utils.One(v)
	v.Copy(x)
	logger.PrintSummarizedPoly("v", v, len(v.Coeffs), numEl2Show)

	aos := NewAoS(params, 100)
	sk, pk, alpha := aos.Setup()
	ctx := aos.Encrypt(x, pk, alpha)
	dk := aos.KeyDer(sk, pk, alpha, v)
	aos.Decrypt(ctx, dk, v)

}
