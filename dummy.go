package dummy

import (
	crand "crypto/rand"
	"math/big"
	mrand "math/rand/v2"
	"strings"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/m0t0k1ch1-go/bigutil/v3"
	"github.com/m0t0k1ch1-go/urlutil"
)

// Bytes returns a random []byte of length n.
func Bytes(n int) []byte {
	b := make([]byte, n)
	crand.Read(b)

	return b
}

// Int64 returns a random non-negative int64.
func Int64() int64 {
	return mrand.Int64()
}

// String returns a random string consisting only of letters and digits.
func String() string {
	return crand.Text()
}

// EthAddress returns a random [ethcommon.Address].
func EthAddress() ethcommon.Address {
	var a ethcommon.Address
	crand.Read(a[:])

	return a
}

// EthHash returns a random [ethcommon.Hash].
func EthHash() ethcommon.Hash {
	var h ethcommon.Hash
	crand.Read(h[:])

	return h
}

// Uint256 returns a random [bigutil.Uint256].
func Uint256() bigutil.Uint256 {
	return bigutil.MustNewUint256(new(big.Int).SetBytes(Bytes(32)))
}

// HTTPURL returns a random [urlutil.HTTPURL] of the form https://<random lowercase letters and digits>.example.com/<random lowercase letters and digits>.
func HTTPURL() urlutil.HTTPURL {
	return urlutil.MustNewHTTPURLFromString(strings.ToLower("https://" + crand.Text() + ".example.com/" + crand.Text()))
}

// Latitude returns a random latitude in degrees, greater than -90 and less than 90, with at most 6 decimal places.
func Latitude() float64 {
	return degrees(90)
}

// Longitude returns a random longitude in degrees, greater than -180 and less than 180, with at most 6 decimal places.
func Longitude() float64 {
	return degrees(180)
}

// degrees returns a random value in degrees, greater than -limit and less than limit, with at most 6 decimal places.
func degrees(limit int) float64 {
	// Draw an integer number of microdegrees, so that the bounds are exact and the result has at most 6 decimal places.
	n := limit*1_000_000 - 1

	return float64(mrand.IntN(2*n+1)-n) / 1_000_000
}
