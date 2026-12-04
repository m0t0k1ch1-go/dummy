package dummy

import (
	"crypto/rand"
	"encoding/binary"
	"math/big"
	"strings"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/m0t0k1ch1-go/bigutil/v3"
	"github.com/m0t0k1ch1-go/urlutil"
)

// Bytes returns a random []byte of length n.
func Bytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)

	return b
}

// Int64 returns a random non-negative int64.
func Int64() int64 {
	return int64(binary.BigEndian.Uint64(Bytes(8)) >> 1)
}

// String returns a random string consisting only of letters and digits.
func String() string {
	return rand.Text()
}

// EthAddress returns a random [ethcommon.Address].
func EthAddress() ethcommon.Address {
	var a ethcommon.Address
	rand.Read(a[:])

	return a
}

// EthHash returns a random [ethcommon.Hash].
func EthHash() ethcommon.Hash {
	var h ethcommon.Hash
	rand.Read(h[:])

	return h
}

// Uint256 returns a random [bigutil.Uint256].
func Uint256() bigutil.Uint256 {
	return bigutil.MustNewUint256(new(big.Int).SetBytes(Bytes(32)))
}

// HTTPURL returns a random [urlutil.HTTPURL] of the form https://<random lowercase letters and digits>.example.com/<random lowercase letters and digits>.
func HTTPURL() urlutil.HTTPURL {
	return urlutil.MustNewHTTPURLFromString(strings.ToLower("https://" + rand.Text() + ".example.com/" + rand.Text()))
}
