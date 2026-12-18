package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/database"
	"github.com/HabibElias/attendergolang/internal/presentation/http/router"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type apiEnvelope struct {
	Success bool            `json:"success"`
	Code    string          `json:"code"`
	Data    json.RawMessage `json:"data"`
}

var (
	testDB  *gorm.DB
	testApp *fiber.App
)

const strongPassword = "Correct-Horse-42!"

func setupTestServer(t *testing.T) *fiber.App {
	return setupTestServerWithBackups(t, "")
}

func setupTestServerWithBackups(t *testing.T, backupDir string) *fiber.App {
	t.Helper()
	config.CFG = &config.Config{
		DB: config.Database{Path: ":memory:"},
		App: config.App{
			Service:     "attender-api-test",
			FrontendURL: "http://localhost:3000",
		},
		Security: config.Security{
			Complexity:      4,
			Secret:          "test-jwt-secret-key-at-least-thirty-two-bytes-long",
			AccessExpiries:  3600,
			RefreshExpiries: 7200,
		},
	}

	db, err := database.OpenSQLite(":memory:")
	require.NoError(t, err)
	require.NoError(t, database.MigrateModels(db))
	testDB = db
	config.CFG.Hardening = config.DefaultHardening(config.CFG.Security.Secret)
	if backupDir != "" {
		config.CFG.Hardening.BackupDir = filepath.Join(backupDir, "primary")
		config.CFG.Hardening.BackupOffsiteDir = filepath.Join(backupDir, "offsite")
	}
	return router.BuildApp(db, config.CFG)
}

func doJSON(t *testing.T, app *fiber.App, method, path, token string, body interface{}) (int, apiEnvelope) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, 5000)
	require.NoError(t, err)
	defer resp.Body.Close()

	var env apiEnvelope
	_ = json.NewDecoder(resp.Body).Decode(&env)
	return resp.StatusCode, env
}

// registerAndLogin signs up, verifies the email out of band, and returns an access token.
func registerAndLogin(t *testing.T, app *fiber.App, name, email string) string {
	t.Helper()
	status, _ := doJSON(t, app, http.MethodPost, "/api/v1/auth/signup", "", map[string]string{
		"fullName": name, "email": email, "password": strongPassword,
	})
	require.Equal(t, http.StatusCreated, status)
	require.NoError(t, testDB.Exec("UPDATE users SET email_verified_at = CURRENT_TIMESTAMP WHERE email = ?", email).Error)
	status, env := doJSON(t, app, http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": email, "password": strongPassword})
	require.Equal(t, http.StatusOK, status)
	var data struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &data))
	require.NotEmpty(t, data.AccessToken)
	return data.AccessToken
}

func TestHTTPWorkflowSmoke(t *testing.T) {
	app := setupTestServer(t)

	status, env := doJSON(t, app, http.MethodGet, "/health", "", nil)
	require.Equal(t, http.StatusOK, status)
	require.True(t, env.Success)

	janeToken := registerAndLogin(t, app, "Dr. Jane Smith", "jane@university.edu")

	status, _ = doJSON(t, app, http.MethodGet, "/api/v1/classes", janeToken, nil)
	require.Equal(t, http.StatusForbidden, status)

	status, env = doJSON(t, app, http.MethodPost, "/api/v1/profile/onboarding", janeToken, map[string]string{
		"role":       "teacher",
		"courseCode": "CS 301",
		"courseName": "Software Engineering",
		"courseRoom": "Room 204",
	})
	require.Equal(t, http.StatusOK, status)
	var onboarded struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &onboarded))
	teacherToken := onboarded.AccessToken

	status, env = doJSON(t, app, http.MethodGet, "/api/v1/classes", teacherToken, nil)
	require.Equal(t, http.StatusOK, status)
	var classes []struct {
		ID   uint   `json:"id"`
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &classes))
	require.Len(t, classes, 1)

	// Create and onboard Alice so she is a real student account, while bob@ remains unregistered.
	aliceToken := registerAndLogin(t, app, "Alice Student", "alice@university.edu")
	_, _ = doJSON(t, app, http.MethodPost, "/api/v1/profile/onboarding", aliceToken, map[string]interface{}{
		"role": "student",
	})

	status, env = doJSON(t, app, http.MethodPost, "/api/v1/classes/students/lookup", teacherToken, map[string]interface{}{
		"emails": []string{"alice@university.edu", "bob@university.edu"},
	})
	require.Equal(t, http.StatusOK, status)
	var lookupRows []struct {
		Email string `json:"email"`
		Found bool   `json:"found"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &lookupRows))
	require.Len(t, lookupRows, 2)
	require.True(t, lookupRows[0].Found)
	require.False(t, lookupRows[1].Found)

	status, _ = doJSON(t, app, http.MethodPost, "/api/v1/classes/students", teacherToken, map[string]interface{}{
		"email":       "missing@university.edu",
		"courseCodes": []string{"CS 301"},
	})
	require.Equal(t, http.StatusNotFound, status)

	status, env = doJSON(t, app, http.MethodPost, "/api/v1/classes/students/bulk", teacherToken, map[string]interface{}{
		"emails":      []string{"alice@university.edu", "bob@university.edu"},
		"courseCodes": []string{"CS 301"},
	})
	require.Equal(t, http.StatusCreated, status)
	var bulkRes struct {
		AddedCount    int      `json:"addedCount"`
		MissingEmails []string `json:"missingEmails"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &bulkRes))
	require.Equal(t, 1, bulkRes.AddedCount)
	require.Equal(t, []string{"bob@university.edu"}, bulkRes.MissingEmails)

	status, env = doJSON(t, app, http.MethodPost, "/api/v1/sessions", teacherToken, map[string]interface{}{
		"classId": classes[0].ID,
	})
	require.Equal(t, http.StatusCreated, status)
	var live struct {
		ID             uint   `json:"id"`
		AttendanceCode string `json:"attendanceCode"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &live))

	bobToken := registerAndLogin(t, app, "Bob Student", "student2@university.edu")
	// Student discover search must succeed during onboarding BEFORE role lock.
	status, env = doJSON(t, app, http.MethodGet, "/api/v1/classes/discover?q=CS%20301", bobToken, nil)
	require.Equal(t, http.StatusOK, status)

	_, env = doJSON(t, app, http.MethodPost, "/api/v1/profile/onboarding", bobToken, map[string]interface{}{
		"role": "student",
	})
	require.NoError(t, json.Unmarshal(env.Data, &onboarded))
	studentToken := onboarded.AccessToken

	status, env = doJSON(t, app, http.MethodGet, "/api/v1/classes/discover?q=CS%20301", studentToken, nil)
	require.Equal(t, http.StatusOK, status)
	var discovered []struct {
		ID uint `json:"id"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &discovered))
	require.Len(t, discovered, 1)

	status, env = doJSON(t, app, http.MethodPost, "/api/v1/classes/join-requests", studentToken, map[string]interface{}{
		"classId": discovered[0].ID,
		"note":    "Please add me to section 1",
	})
	require.Equal(t, http.StatusCreated, status)
	var joinReq struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(env.Data, &joinReq))

	status, _ = doJSON(t, app, http.MethodPatch, "/api/v1/classes/join-requests/"+joinReq.ID+"/review", teacherToken, map[string]string{
		"decision": "approved",
	})
	require.Equal(t, http.StatusOK, status)

	status, _ = doJSON(t, app, http.MethodPost, "/api/v1/sessions", studentToken, map[string]interface{}{
		"classId": classes[0].ID,
	})
	require.Equal(t, http.StatusForbidden, status)

	status, _ = doJSON(t, app, http.MethodPost, "/api/v1/attendance/checkin", studentToken, map[string]interface{}{
		"code":           live.AttendanceCode,
		"channel":        "code",
		"distanceMeters": 10,
	})
	require.Equal(t, http.StatusCreated, status)

	status, _ = doJSON(t, app, http.MethodGet, fmt.Sprintf("/api/v1/sessions/%d", live.ID), teacherToken, nil)
	require.Equal(t, http.StatusOK, status)

	status, _ = doJSON(t, app, http.MethodGet, "/api/v1/dashboard", teacherToken, nil)
	require.Equal(t, http.StatusOK, status)

	status, _ = doJSON(t, app, http.MethodGet, "/api/v1/calendar", studentToken, nil)
	require.Equal(t, http.StatusOK, status)

	status, _ = doJSON(t, app, http.MethodPost, fmt.Sprintf("/api/v1/sessions/%d/close", classes[0].ID), teacherToken, nil)
	require.Equal(t, http.StatusOK, status)

	// Deleting a class must not leave orphaned join requests in the student's list.
	var studentReqs []struct {
		ID string `json:"id"`
	}
	_, env = doJSON(t, app, http.MethodGet, "/api/v1/classes/join-requests", studentToken, nil)
	require.NoError(t, json.Unmarshal(env.Data, &studentReqs))
	require.Len(t, studentReqs, 1)

	status, _ = doJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/v1/classes/%d", classes[0].ID), teacherToken, nil)
	require.Equal(t, http.StatusOK, status)

	_, env = doJSON(t, app, http.MethodGet, "/api/v1/classes/join-requests", studentToken, nil)
	require.NoError(t, json.Unmarshal(env.Data, &studentReqs))
	require.Empty(t, studentReqs)
}
