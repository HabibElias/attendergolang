package security

import (
	"encoding/base32"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// RFC 6238 Appendix B, SHA1 seed "12345678901234567890".
func TestTOTPMatchesRFCVectors(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	cases := map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"}
	for ts, want := range cases {
		got, err := TOTPCode(secret, ts/30)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}

func TestVerifyTOTPRejectsReplay(t *testing.T) {
	secret, err := NewTOTPSecret()
	require.NoError(t, err)
	now := time.Now()
	code, err := TOTPCode(secret, TOTPStep(now))
	require.NoError(t, err)
	step, ok := VerifyTOTP(secret, code, now, 0)
	require.True(t, ok)
	_, ok = VerifyTOTP(secret, code, now, step)
	require.False(t, ok, "same code must not verify twice")
}

func TestCipherRoundTrip(t *testing.T) {
	c, err := NewCipher(make([]byte, 32))
	require.NoError(t, err)
	enc, err := c.EncryptString("secret")
	require.NoError(t, err)
	require.NotContains(t, enc, "secret")
	dec, err := c.DecryptString(enc)
	require.NoError(t, err)
	require.Equal(t, "secret", dec)
}
