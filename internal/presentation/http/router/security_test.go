package router_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/stretchr/testify/require"
)

func loginRaw(t *testing.T, _ interface{}, email, password string) (int, apiEnvelope) {
	t.Helper()
	return doJSON(t, testApp, http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": email, "password": password})
}

func TestPasswordPolicyAndEnumerationResistance(t *testing.T) {
	testApp = setupTestServer(t)
	status, env := doJSON(t, testApp, http.MethodPost, "/api/v1/auth/signup", "", map[string]string{
		"fullName": "Weak Pass", "email": "weak@university.edu", "password": "password1234",
	})
	require.Equal(t, http.StatusUnprocessableEntity, status)
	require.Equal(t, "VALIDATION_FAILED", env.Code)

	registerAndLogin(t, testApp, "Real User", "real@university.edu")
	status, env = doJSON(t, testApp, http.MethodPost, "/api/v1/auth/signup", "", map[string]string{
		"fullName": "Imposter", "email": "real@university.edu", "password": strongPassword,
	})
	require.Equal(t, http.StatusCreated, status, "existing email must look identical to a new signup")
	require.Contains(t, string(env.Data), "verificationRequired")
}

func TestUnverifiedEmailCannotLogin(t *testing.T) {
	testApp = setupTestServer(t)
	status, _ := doJSON(t, testApp, http.MethodPost, "/api/v1/auth/signup", "", map[string]string{
		"fullName": "New Person", "email": "new@university.edu", "password": strongPassword,
	})
	require.Equal(t, http.StatusCreated, status)
	status, env := loginRaw(t, testApp, "new@university.edu", strongPassword)
	require.Equal(t, http.StatusForbidden, status)
	require.Equal(t, "EMAIL_NOT_VERIFIED", env.Code)
}

func TestAccountLockoutAfterFailedAttempts(t *testing.T) {
	testApp = setupTestServer(t)
	registerAndLogin(t, testApp, "Lock Target", "lock@university.edu")
	var status int
	var env apiEnvelope
	for i := 0; i < 5; i++ {
		status, env = loginRaw(t, testApp, "lock@university.edu", "Wrong-Password-99!")
	}
	require.Equal(t, http.StatusLocked, status)
	require.Equal(t, "ACCOUNT_LOCKED", env.Code)
	status, _ = loginRaw(t, testApp, "lock@university.edu", strongPassword)
	require.Equal(t, http.StatusLocked, status, "correct password is refused while locked")

	var alerts int64
	require.NoError(t, testDB.Table("security_alerts").Where("type = ?", "account_lockout").Count(&alerts).Error)
	require.Equal(t, int64(1), alerts)
}

func TestLogoutRevokesAccessTokenImmediately(t *testing.T) {
	testApp = setupTestServer(t)
	token := registerAndLogin(t, testApp, "Logout User", "logout@university.edu")
	status, _ := doJSON(t, testApp, http.MethodGet, "/api/v1/profile", token, nil)
	require.Equal(t, http.StatusOK, status)
	status, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/auth/logout", token, nil)
	require.Equal(t, http.StatusOK, status)
	status, _ = doJSON(t, testApp, http.MethodGet, "/api/v1/profile", token, nil)
	require.Equal(t, http.StatusUnauthorized, status)
}

func TestRefreshRotationAndReuseDetection(t *testing.T) {
	testApp = setupTestServer(t)
	registerAndLogin(t, testApp, "Rotate User", "rotate@university.edu")
	_, env := loginRaw(t, testApp, "rotate@university.edu", strongPassword)
	var tokens struct{ AccessToken, RefreshToken string }
	require.NoError(t, json.Unmarshal(env.Data, &tokens))

	status, env := doJSON(t, testApp, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": tokens.RefreshToken})
	require.Equal(t, http.StatusOK, status)
	var rotated struct{ AccessToken, RefreshToken string }
	require.NoError(t, json.Unmarshal(env.Data, &rotated))
	require.NotEqual(t, tokens.RefreshToken, rotated.RefreshToken)

	// Simulate an attacker replaying the old token after the grace window.
	require.NoError(t, testDB.Exec("UPDATE sessions SET terminated_at = ? WHERE revoked_reason = 'rotated'", time.Now().Add(-time.Minute)).Error)
	status, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": tokens.RefreshToken})
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doJSON(t, testApp, http.MethodGet, "/api/v1/profile", rotated.AccessToken, nil)
	require.Equal(t, http.StatusUnauthorized, status, "whole token family is revoked on reuse")
}

func TestMFAEnrollmentAndLogin(t *testing.T) {
	testApp = setupTestServer(t)
	token := registerAndLogin(t, testApp, "Mfa User", "mfa@university.edu")
	status, env := doJSON(t, testApp, http.MethodPost, "/api/v1/account/mfa/setup", token, nil)
	require.Equal(t, http.StatusOK, status)
	var setup struct{ Secret, QRDataURL string }
	require.NoError(t, json.Unmarshal(env.Data, &setup))
	require.True(t, strings.HasPrefix(setup.QRDataURL, "data:image/png;base64,"))

	code, _ := security.TOTPCode(setup.Secret, security.TOTPStep(time.Now()))
	status, env = doJSON(t, testApp, http.MethodPost, "/api/v1/account/mfa/enable", token, map[string]string{"code": code})
	require.Equal(t, http.StatusOK, status)
	var backup struct{ Codes []string }
	require.NoError(t, json.Unmarshal(env.Data, &backup))
	require.Len(t, backup.Codes, 10)

	_, env = loginRaw(t, testApp, "mfa@university.edu", strongPassword)
	var challenge struct {
		MFARequired bool   `json:"mfaRequired"`
		MFAToken    string `json:"mfaToken"`
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &challenge))
	require.True(t, challenge.MFARequired)
	require.Empty(t, challenge.AccessToken, "no tokens before the second factor")

	status, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/auth/mfa/verify", "", map[string]string{"mfaToken": challenge.MFAToken, "code": code})
	require.Equal(t, http.StatusUnauthorized, status, "a TOTP code cannot be replayed")
	status, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/auth/mfa/verify", "", map[string]string{"mfaToken": challenge.MFAToken, "code": backup.Codes[0]})
	require.Equal(t, http.StatusOK, status)
	status, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/auth/mfa/verify", "", map[string]string{"mfaToken": challenge.MFAToken, "code": backup.Codes[0]})
	require.Equal(t, http.StatusUnauthorized, status, "backup codes are single use")
}
