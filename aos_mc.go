package AoS

import (
	"AoS/utils"

	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
	"github.com/tuneinsight/lattigo/v6/utils/sampling"
)

type MultiClintAoS struct {
	m             int // number of samples
	params        bgv.Parameters
	normSampler   *ring.GaussianSampler
	ternSampler   *ring.TernarySampler
	uniSampler    *ring.UniformSampler
	basisExtender *ring.BasisExtender
}

// NewMultiClintAoS returns an instance of Ace of Spade for multi-client setup
func NewMultiClintAoS(params bgv.Parameters, numSample int) *MultiClintAoS {
	return &MultiClintAoS{
		params: params,
		m:      numSample,
	}
}

// initiate all the samplers
func (aos *MultiClintAoS) initSamplers() {
	var err error
	ringQ := aos.params.RingQ()
	ringT := aos.params.RingT()

	prng, err := sampling.NewKeyedPRNG([]byte("my-random-seed-xD"))
	utils.HandleError(err)

	aos.normSampler = ring.NewGaussianSampler(prng, ringQ, ring.DiscreteGaussian{
		Sigma: 3.2,
		Bound: 19,
	}, false)

	aos.ternSampler, err = ring.NewTernarySampler(prng, ringQ, ring.Ternary{P: 0.5}, false)
	utils.HandleError(err)

	aos.uniSampler = ring.NewUniformSampler(prng, ringQ)

	aos.basisExtender = ring.NewBasisExtender(ringQ, ringT)

	return
}

func (aos *MultiClintAoS) Setup() ([]ring.Poly, []PublicKey, ring.Poly, ring.Poly) {
	//logger := utils.NewLogger(DEBUGINF)
	//logger.PrintHeader("Setup")

	aos.initSamplers()
	ringQ := aos.params.RingQ()
	t := aos.params.PlaintextModulus()
	normSampler := aos.normSampler
	ternSampler := aos.ternSampler
	uniSampler := aos.uniSampler

	// create a polynomial ring and sample the sk
	sks := make([]ring.Poly, aos.m)
	for i := 0; i < aos.m; i++ {
		sks[i] = ternSampler.ReadNew()
	}

	// sample a random polynomial
	a := uniSampler.ReadNew()

	// sample e0 and eAL
	e0 := make([]ring.Poly, aos.m)
	for i := 0; i < aos.m; i++ {
		e0[i] = normSampler.ReadNew()
	}
	eAL := normSampler.ReadNew()

	// sample alpha
	alpha := ternSampler.ReadNew()

	tmp1 := ringQ.NewPoly()
	tmp2 := ringQ.NewPoly()
	kAL := ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(a, alpha, tmp1) // (a*alpha)
	ringQ.MulScalar(eAL, t, tmp2)             // (t*eAL)
	ringQ.Add(tmp1, tmp2, kAL)                // kAL = (a*alpha) + (t*eAL)

	// generate public keys
	pks := make([]PublicKey, aos.m)
	for i := 0; i < aos.m; i++ {
		aInv := ringQ.NewPoly()
		tmp1 = ringQ.NewPoly()
		tmp2 = ringQ.NewPoly()
		bi := ringQ.NewPoly()

		pks[i] = PublicKey{
			b: ringQ.NewPoly(),
			a: ringQ.NewPoly(),
		}

		ringQ.Neg(a, aInv)                            // (-a)
		ringQ.MulCoeffsMontgomery(aInv, sks[i], tmp1) // (-a*sk[i])
		ringQ.MulScalar(e0[i], t, tmp2)               // (t*e0[i])
		ringQ.Add(tmp1, tmp2, bi)                     // bi = (-a*sk[i]) + (t*e0[i])
		pks[i].b = bi
		pks[i].a = a
	}

	// Debug logs
	//logger.PrintSummarizedPoly("a", a, len(a.Coeffs), 10)
	//logger.PrintSummarizedPoly("e0", e0[0], len(e0[0].Coeffs), 10)
	//logger.PrintSummarizedPoly("eAL", eAL, len(eAL.Coeffs), 10)
	//logger.PrintSummarizedPoly("alpha", alpha, len(alpha.Coeffs), 10)
	//logger.PrintSummarizedPoly("k_alpha", kAL, len(kAL.Coeffs), 10)
	//logger.PrintSummarizedPoly("sk[0]", sks[0], len(sks[0].Coeffs), 10)
	//logger.PrintSummarizedPoly("pk[0].a", pks[0].a, len(pks[0].a.Coeffs), 10)
	//logger.PrintSummarizedPoly("pk[0].b", pks[0].b, len(pks[0].b.Coeffs), 10)

	return sks, pks, kAL, alpha
}

func (aos *MultiClintAoS) Encrypt(pk PublicKey, x ring.Poly, alpha ring.Poly) Ciphertext {
	//logger := utils.NewLogger(DEBUGINF)
	//logger.PrintHeader("Encrypt")
	ringQ := aos.params.RingQ()
	t := aos.params.PlaintextModulus()
	ternSampler := aos.ternSampler
	normSampler := aos.normSampler

	// sample u and errors
	u := ternSampler.ReadNew()
	e1 := normSampler.ReadNew()
	e2 := normSampler.ReadNew()

	c1 := ringQ.NewPoly()
	c2 := ringQ.NewPoly()

	// calculate c1
	tmp1 := ringQ.NewPoly()
	tmp2 := ringQ.NewPoly()
	tmp3 := ringQ.NewPoly()
	temp := ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(pk.b, alpha, tmp1) // (b*alpha)
	ringQ.MulScalar(e1, t, tmp2)                 // (t*e1)
	ringQ.MulCoeffsMontgomery(u, x, tmp3)        // (u*x)
	ringQ.Add(tmp1, tmp2, temp)                  // temp = (b*alpha) + (t*e1)
	ringQ.Add(temp, tmp3, c1)                    // c1 = (b*alpha) + (t*e1) + (u*x)

	// calculate c2
	tmp1 = ringQ.NewPoly()
	tmp2 = ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(pk.a, alpha, tmp1) // (a*alpha)
	ringQ.MulScalar(e2, t, tmp2)                 // (t*e2)
	ringQ.Add(tmp1, tmp2, temp)                  // temp = (a*alpha) + (t*e2)
	ringQ.Sub(temp, u, c2)                       // c2 = (a*alpha) + (t*e2) - u

	//logger.PrintSummarizedPoly("u", u, len(u.Coeffs), 10)
	//logger.PrintSummarizedPoly("e1", e1, len(e1.Coeffs), 10)
	//logger.PrintSummarizedPoly("e2", e2, len(e2.Coeffs), 10)
	//logger.PrintSummarizedPoly("c1", c1, len(c1.Coeffs), 10)
	//logger.PrintSummarizedPoly("c2", c2, len(c2.Coeffs), 10)

	return Ciphertext{
		c1, c2,
	}

}

func (aos *MultiClintAoS) KeyDer(sk []ring.Poly, kAL ring.Poly, v ring.Poly) []ring.Poly {
	//logger := utils.NewLogger(DEBUGINF)
	//logger.PrintHeader("KeyDerivation")
	ringQ := aos.params.RingQ()
	t := aos.params.PlaintextModulus()
	normSampler := aos.normSampler

	// sample error
	e3 := normSampler.ReadNew()

	dk := make([]ring.Poly, aos.m)
	for i := 0; i < aos.m; i++ {
		dk[i] = ringQ.NewPoly()
		tmp1 := ringQ.NewPoly()

		ringQ.Sub(sk[i], v, tmp1)                   // (sk[i]-v)
		ringQ.MulCoeffsMontgomery(kAL, tmp1, dk[i]) // k_alpha * (sk[i]-v)
		ringQ.MulScalarThenAdd(e3, t, dk[i])        // dk[i] = (k_alpha * (sk[i]-v)) + (t*e3)
	}

	//logger.PrintSummarizedPoly("e3", e3, len(e3.Coeffs), 10)
	//logger.PrintSummarizedPoly("dk[0]", dk[0], len(dk[0].Coeffs), 10)

	return dk
}

func (aos *MultiClintAoS) Decrypt(dk []ring.Poly, v ring.Poly, ctx Ciphertext) []ring.Poly {
	// logger := utils.NewLogger(DEBUG)
	// logger.PrintHeader("Decrypt")
	ringQ := aos.params.RingQ()
	ringT := aos.params.RingT()

	y := make([]ring.Poly, aos.m)
	res := make([]ring.Poly, aos.m)
	for i := 0; i < aos.m; i++ {
		y[i] = ringQ.NewPoly()
		res[i] = ringT.NewPoly()
		ringQ.Add(ctx.c1, dk[i], y[i])                    // c1 + dk[i]
		ringQ.MulCoeffsMontgomeryThenAdd(ctx.c2, v, y[i]) // y_i = c1 + dk[i] + (c2*v)
		ringT.Reduce(y[i], res[i])                        // reduce to plaintext modulus
	}

	// logger.PrintSummarizedPoly("y[0]", y[0], len(y[0].Coeffs), 10)
	// logger.PrintSummarizedPoly("res[0]", res[0], len(res[0].Coeffs), 10)

	return res
}

func (aos *MultiClintAoS) TokGen(sk, oldAlpha ring.Poly) []ring.Poly {
	ringQ := aos.params.RingQ()
	t := aos.params.PlaintextModulus()

	newAlpha := aos.ternSampler.ReadNew()
	eTK1 := aos.normSampler.ReadNew()
	eTK2 := aos.normSampler.ReadNew()

	tkAlpha := make([]ring.Poly, 2)
	tkAlpha[0] = ringQ.NewPoly()
	tkAlpha[1] = ringQ.NewPoly()
	tmp := ringQ.NewPoly()
	ringQ.MulScalar(eTK1, t, tkAlpha[0])                  // t.eTK1
	ringQ.MulScalar(eTK2, t, tkAlpha[1])                  // t.eTK2
	ringQ.Sub(newAlpha, oldAlpha, tmp)                    // newAlpha - oldAlpha
	ringQ.MulCoeffsMontgomeryThenAdd(sk, tmp, tkAlpha[0]) // sk * (newAlpha - oldAlpha) + t.eTK1
	ringQ.MulCoeffsMontgomeryThenAdd(sk, tmp, tkAlpha[1]) // sk * (newAlpha - oldAlpha) + t.eTK2
	return tkAlpha
}

func (aos *MultiClintAoS) Update(tkAlpha []ring.Poly, ctx Ciphertext) Ciphertext {
	ringQ := aos.params.RingQ()

	newC1 := ringQ.NewPoly()
	newC2 := ringQ.NewPoly()
	ringQ.MulCoeffsMontgomery(tkAlpha[0], ctx.c1, newC1) // tk0 * c1
	ringQ.MulCoeffsMontgomery(tkAlpha[1], ctx.c2, newC2) // tk1 * c2

	return Ciphertext{newC1, newC2}

}
