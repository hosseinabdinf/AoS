package AoS

import (
	"AoS/utils"

	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
	"github.com/tuneinsight/lattigo/v6/utils/sampling"
)

const numEl2Show = 50

type AoS struct {
	m             int // number of samples
	params        bgv.Parameters
	xeSampler     ring.Sampler
	xsSampler     ring.Sampler
	uniSampler    ring.Sampler
	basisExtender *ring.BasisExtender
}

// NewAoS returns an instance of Ace of Spade
func NewAoS(params bgv.Parameters, numSample int) *AoS {
	if numSample > params.N() {
		panic("Number of Samples is larger than params.N()!")
	}
	return &AoS{
		params: params,
		m:      numSample,
	}
}

// initiate all the samplers
func (aos *AoS) initSamplers() {
	var err error
	xe := aos.params.Xe()
	xs := aos.params.Xs()
	ringQ := aos.params.RingQ()
	ringT := aos.params.RingT()

	prng, err := sampling.NewKeyedPRNG([]byte("my-random-seed-xD"))
	utils.HandleError(err)

	aos.xeSampler, err = ring.NewSampler(prng, ringQ, xe, false)
	utils.HandleError(err)

	aos.xsSampler, err = ring.NewSampler(prng, ringQ, xs, false)
	utils.HandleError(err)

	aos.uniSampler = ring.NewUniformSampler(prng, ringQ)

	aos.basisExtender = ring.NewBasisExtender(ringQ, ringT)

	return
}

func (aos *AoS) Setup() (sk ring.Poly, pk PublicKey, alpha ring.Poly) {
	logger := utils.NewLogger(DEBUG)
	logger.PrintMessage("Setup")
	aos.initSamplers()

	t := aos.params.PlaintextModulus()
	ringQ := aos.params.RingQ()

	sk = aos.xsSampler.ReadNew()
	alpha = aos.xsSampler.ReadNew()
	e := aos.xeSampler.ReadNew()
	a := aos.uniSampler.ReadNew()
	//ringQ.NTT(sk, sk)
	//ringQ.NTT(alpha, alpha)
	//ringQ.NTT(e, e)
	//ringQ.NTT(a, a)

	b := ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(a, sk, b)
	ringQ.MulScalarThenAdd(e, t, b) // a.sk + t.e

	pk.a = a
	pk.b = b
	logger.PrintSummarizedPoly("sk", sk, len(sk.Coeffs), numEl2Show)
	logger.PrintSummarizedPoly("e", e, len(e.Coeffs), numEl2Show)
	logger.PrintSummarizedPoly("a", a, len(a.Coeffs), numEl2Show)
	logger.PrintSummarizedPoly("b", b, len(b.Coeffs), numEl2Show)
	return
}

func (aos *AoS) Encrypt(x ring.Poly, pk PublicKey, alpha ring.Poly) Ciphertext {
	logger := utils.NewLogger(DEBUG)
	logger.PrintMessage("Encrypt")

	t := aos.params.PlaintextModulus()
	ringQ := aos.params.RingQ()

	u := aos.xsSampler.ReadNew()
	e0 := aos.xeSampler.ReadNew()
	e1 := aos.xeSampler.ReadNew()
	//ringQ.NTT(u, u)
	//ringQ.NTT(e0, e0)
	//ringQ.NTT(e1, e1)

	tmp := ringQ.NewPoly()
	c1 := ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(pk.a, alpha, tmp) // a.alpha
	ringQ.MulScalarThenAdd(e0, t, tmp)          // a.alpha + t.e0
	ringQ.Add(tmp, u, c1)                       // c1 = a.alpha + t.e0 + u

	tmp.Zero()
	c2 := ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(pk.b, alpha, tmp) // b.alpha
	ringQ.MulScalarThenAdd(e1, t, tmp)          // b.alpha + t.e1
	ringQ.MulCoeffsMontgomeryThenAdd(x, u, tmp) // b.alpha + t.e1 + u.x
	copy(c2.Coeffs, tmp.Coeffs)
	//logger.PrintSummarizedPoly("c1", c1, len(c1.Coeffs), numEl2Show)
	//logger.PrintSummarizedPoly("c2", c2, len(c2.Coeffs), numEl2Show)
	return Ciphertext{
		c1,
		c2,
	}
}

func (aos *AoS) KeyDer(sk ring.Poly, pk PublicKey, alpha ring.Poly, v ring.Poly) ring.Poly {
	logger := utils.NewLogger(DEBUG)
	logger.PrintMessage("KeyDerivation")

	//t := aos.params.PlaintextModulus()
	ringQ := aos.params.RingQ()

	dk := ringQ.NewPoly()
	tmp1 := ringQ.NewPoly()
	tmp2 := ringQ.NewPoly()

	ringQ.MulCoeffsMontgomery(pk.a, alpha, tmp1) // a.alpha
	ringQ.Sub(sk, v, tmp2)                       // sk - v
	ringQ.MulCoeffsMontgomery(tmp1, tmp2, dk)    // (a.alpha) * (sk - v)

	logger.PrintSummarizedPoly("dk", dk, len(dk.Coeffs), numEl2Show)
	return dk
}

func (aos *AoS) Decrypt(ct Ciphertext, dk ring.Poly, v ring.Poly) []uint64 {
	res := make([]uint64, aos.params.N())
	logger := utils.NewLogger(DEBUG)
	logger.PrintMessage("KeyDerivation")

	ringQ := aos.params.RingQ()
	ringT := aos.params.RingT()

	tmp1 := ringQ.NewPoly()
	tmp2 := ringQ.NewPoly()
	y := ringQ.NewPoly()
	yT := ringT.NewPoly()

	ringQ.Sub(ct.c2, dk, tmp1)                // c2 - dk
	ringQ.MulCoeffsMontgomery(v, ct.c1, tmp2) // v.c1
	ringQ.Sub(tmp1, tmp2, y)                  // y = c2 - dk - (v.c1)
	//ringQ.INTT(y, y)
	ringT.Reduce(y, yT)
	// logger.PrintSummarizedPoly("y: ", y, len(y.Coeffs), numEl2Show)
	// logger.PrintSummarizedPoly("yT: ", yT, len(yT.Coeffs), numEl2Show)
	return res
}
