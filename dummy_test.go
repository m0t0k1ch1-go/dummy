package dummy_test

import (
	"testing"

	"github.com/m0t0k1ch1-go/urlutil"
	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/dummy"
)

func TestBytes(t *testing.T) {
	t.Run("length", func(t *testing.T) {
		tcs := []struct {
			name string
			in   int
		}{
			{
				"zero",
				0,
			},
			{
				"positive",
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

	t.Run("uniqueness", func(t *testing.T) {
		require.NotEqual(t, dummy.Bytes(32), dummy.Bytes(32))
	})
}

func TestString(t *testing.T) {
	t.Run("characters", func(t *testing.T) {
		require.Regexp(t, `^[0-9A-Za-z]+$`, dummy.String())
	})

	t.Run("uniqueness", func(t *testing.T) {
		require.NotEqual(t, dummy.String(), dummy.String())
	})
}

func TestEthAddress(t *testing.T) {
	t.Run("uniqueness", func(t *testing.T) {
		require.NotEqual(t, dummy.EthAddress(), dummy.EthAddress())
	})
}

func TestEthHash(t *testing.T) {
	t.Run("uniqueness", func(t *testing.T) {
		require.NotEqual(t, dummy.EthHash(), dummy.EthHash())
	})
}

func TestUint256(t *testing.T) {
	t.Run("uniqueness", func(t *testing.T) {
		require.NotEqual(t, dummy.Uint256().String(), dummy.Uint256().String())
	})
}

func TestHTTPURL(t *testing.T) {
	t.Run("format", func(t *testing.T) {
		require.Regexp(t, `^https://[0-9a-z]+\.example\.com/[0-9a-z]+$`, dummy.HTTPURL().String())
	})

	t.Run("round trip", func(t *testing.T) {
		hu := dummy.HTTPURL()

		parsed, err := urlutil.NewHTTPURLFromString(hu.String())
		require.NoError(t, err)
		require.Equal(t, hu, parsed)
	})

	t.Run("uniqueness", func(t *testing.T) {
		require.NotEqual(t, dummy.HTTPURL(), dummy.HTTPURL())
	})
}
