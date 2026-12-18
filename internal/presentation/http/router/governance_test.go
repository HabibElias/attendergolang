package router_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/stretchr/testify/require"
)

// makeAdmin promotes a fresh account to admin with MFA enrolled and returns a token.
func makeAdmin(t *testing.T, name, email string) string {
	t.Helper()
	token := registerAndLogin(t, testApp, name, email)
	require.NoError(t, testDB.Exec("UPDATE users SET role = 'admin', profile_complete = 1 WHERE email = ?", email).Error)
	_, env := doJSON(t, testApp, http.MethodPost, "/api/v1/account/mfa/setup", token, nil)
	var setup struct{ Secret string }
	require.NoError(t, json.Unmarshal(env.Data, &setup))
	code, _ := security.TOTPCode(setup.Secret, security.TOTPStep(time.Now()))
	status, _ := doJSON(t, testApp, http.MethodPost, "/api/v1/account/mfa/enable", token, map[string]string{"code": code})
	require.Equal(t, http.StatusOK, status)
	return token
}

func TestAdminRoutesRequireAdminRoleAndMFA(t *testing.T) {
	testApp = setupTestServer(t)
	student := registerAndLogin(t, testApp, "Plain Student", "plain@university.edu")
	_, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/profile/onboarding", student, map[string]string{"role": "student"})
	status, _ := doJSON(t, testApp, http.MethodGet, "/api/v1/admin/users", student, nil)
	require.Equal(t, http.StatusForbidden, status)

	noMFA := registerAndLogin(t, testApp, "Fresh Admin", "fresh.admin@university.edu")
	require.NoError(t, testDB.Exec("UPDATE users SET role = 'admin' WHERE email = ?", "fresh.admin@university.edu").Error)
	status, env := doJSON(t, testApp, http.MethodGet, "/api/v1/admin/users", noMFA, nil)
	require.Equal(t, http.StatusForbidden, status)
	require.Equal(t, "MFA_REQUIRED", env.Code)

	admin := makeAdmin(t, "Real Admin", "real.admin@university.edu")
	status, _ = doJSON(t, testApp, http.MethodGet, "/api/v1/admin/users", admin, nil)
	require.Equal(t, http.StatusOK, status)
	status, _ = doJSON(t, testApp, http.MethodGet, "/api/v1/classes", admin, nil)
	require.Equal(t, http.StatusForbidden, status, "admins get no classroom data (least privilege)")
}

func TestRoleChangeSeparationOfDuties(t *testing.T) {
	testApp = setupTestServer(t)
	adminA := makeAdmin(t, "Admin Alpha", "alpha@university.edu")
	adminB := makeAdmin(t, "Admin Bravo", "bravo@university.edu")
	student := registerAndLogin(t, testApp, "Role Seeker", "seeker@university.edu")
	_, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/profile/onboarding", student, map[string]string{"role": "student"})

	var target struct{ ID string }
	require.NoError(t, testDB.Raw("SELECT id FROM users WHERE email = ?", "seeker@university.edu").Scan(&target).Error)
	status, env := doJSON(t, testApp, http.MethodPost, "/api/v1/account/role-requests", adminA, map[string]string{
		"targetUserId": target.ID, "toRole": "teacher", "reason": "Hired as adjunct lecturer for CS 301",
	})
	require.Equal(t, http.StatusCreated, status)
	var req struct{ ID string }
	require.NoError(t, json.Unmarshal(env.Data, &req))

	status, env = doJSON(t, testApp, http.MethodPatch, "/api/v1/admin/role-requests/"+req.ID+"/review", adminA, map[string]string{"decision": "approve"})
	require.Equal(t, http.StatusForbidden, status)
	require.Equal(t, "SEPARATION_OF_DUTIES", env.Code)

	status, _ = doJSON(t, testApp, http.MethodPatch, "/api/v1/admin/role-requests/"+req.ID+"/review", adminB, map[string]string{"decision": "approve", "note": "HR confirmed"})
	require.Equal(t, http.StatusOK, status)
	var role string
	require.NoError(t, testDB.Raw("SELECT role FROM users WHERE email = ?", "seeker@university.edu").Scan(&role).Error)
	require.Equal(t, "teacher", role)
	status, _ = doJSON(t, testApp, http.MethodGet, "/api/v1/profile", student, nil)
	require.Equal(t, http.StatusUnauthorized, status, "role change forces re-authentication")
}

func TestAuditChainDetectsTampering(t *testing.T) {
	testApp = setupTestServer(t)
	admin := makeAdmin(t, "Audit Admin", "auditor@university.edu")
	status, env := doJSON(t, testApp, http.MethodGet, "/api/v1/admin/audit-logs/verify", admin, nil)
	require.Equal(t, http.StatusOK, status)
	var report struct {
		Valid   bool `json:"valid"`
		Entries int  `json:"entries"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &report))
	require.True(t, report.Valid)
	require.Greater(t, report.Entries, 3)

	err := testDB.Exec("UPDATE audit_logs SET outcome = 'success' WHERE id = 1").Error
	require.Error(t, err, "append-only trigger blocks edits")

	// Bypass the trigger as a DB-level attacker would, then verify detection.
	require.NoError(t, testDB.Exec("DROP TRIGGER audit_logs_no_update").Error)
	require.NoError(t, testDB.Exec("UPDATE audit_logs SET actor_email = 'someone-else@x.com' WHERE id = 2").Error)
	_, env = doJSON(t, testApp, http.MethodGet, "/api/v1/admin/audit-logs/verify", admin, nil)
	require.NoError(t, json.Unmarshal(env.Data, &report))
	require.False(t, report.Valid)
}

func TestBackupCreateAndRestoreTest(t *testing.T) {
	testApp = setupTestServerWithBackups(t, t.TempDir())
	admin := makeAdmin(t, "Backup Admin", "backup.admin@university.edu")
	status, env := doJSON(t, testApp, http.MethodPost, "/api/v1/admin/backups", admin, nil)
	require.Equal(t, http.StatusOK, status)
	var info struct {
		Name    string `json:"name"`
		Offsite bool   `json:"offsite"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &info))
	require.True(t, info.Offsite)

	status, env = doJSON(t, testApp, http.MethodPost, "/api/v1/admin/backups/"+info.Name+"/verify", admin, nil)
	require.Equal(t, http.StatusOK, status)
	var rep struct {
		OK    bool  `json:"ok"`
		Users int64 `json:"users"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &rep))
	require.True(t, rep.OK)
	require.Equal(t, int64(1), rep.Users)

	status, _ = doJSON(t, testApp, http.MethodPost, "/api/v1/admin/backups/..%2F..%2Fetc/verify", admin, nil)
	require.NotEqual(t, http.StatusOK, status, "path traversal names are rejected")
}
