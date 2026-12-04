package dummy_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/dummy"
)

func TestBytes(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		tcs := []struct {
			name string
			in   int
		}{
			{
				"zero length",
				0,
			},
			{
				"positive length",
				32,
			},
		}

		for _, tc := range tcs {
			t.Run(tc.name, func(t *testing.T) {
				b := dummy.Bytes(tc.in)
				require.Len(t, b, tc.in)
			})
		}
	})

	t.Run("success: no collision", func(t *testing.T) {
		b1 := dummy.Bytes(32)
		b2 := dummy.Bytes(32)
		require.NotEqual(t, b1, b2)
	})
}

func TestInt64(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		for range 100 {
			i := dummy.Int64()
			require.GreaterOrEqual(t, i, int64(0))
		}
	})

	t.Run("success: no collision", func(t *testing.T) {
		i1 := dummy.Int64()
		i2 := dummy.Int64()
		require.NotEqual(t, i1, i2)
	})
}

func TestString(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		s := dummy.String()
		require.Regexp(t, `^[0-9A-Za-z]+$`, s)
	})

	t.Run("success: no collision", func(t *testing.T) {
		s1 := dummy.String()
		s2 := dummy.String()
		require.NotEqual(t, s1, s2)
	})
}

func TestEthAddress(t *testing.T) {
	t.Run("success: no collision", func(t *testing.T) {
		a1 := dummy.EthAddress()
		a2 := dummy.EthAddress()
		require.NotEqual(t, a1, a2)
	})
}

func TestEthHash(t *testing.T) {
	t.Run("success: no collision", func(t *testing.T) {
		h1 := dummy.EthHash()
		h2 := dummy.EthHash()
		require.NotEqual(t, h1, h2)
	})
}

func TestUint256(t *testing.T) {
	t.Run("success: no collision", func(t *testing.T) {
		x1 := dummy.Uint256()
		x2 := dummy.Uint256()
		require.NotEqual(t, x1.String(), x2.String())
	})
}

func TestHTTPURL(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		hu := dummy.HTTPURL()
		require.Regexp(t, `^https://[0-9a-z]+\.example\.com/[0-9a-z]+$`, hu.String())
	})

	t.Run("success: no collision", func(t *testing.T) {
		hu1 := dummy.HTTPURL()
		hu2 := dummy.HTTPURL()
		require.NotEqual(t, hu1.String(), hu2.String())
	})
}
