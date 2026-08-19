package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"database/sql"

	"wansaturator/internal/config"
	"wansaturator/internal/db"
	"wansaturator/internal/scheduler"
)

// ---------- helpers ----------

type mockEngineController struct{}

func (m *mockEngineController) StartEngines(_ context.Context, _, _ int) error { return nil }
func (m *mockEngineController) StopEngines()                                   {}
func (m *mockEngineController) IsRunning() bool                                { return false }

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	d, err := db.OpenDB(":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func testApp(t *testing.T) *App {
	t.Helper()
	d := testDB(t)
	cfg := config.New(d)
	ctrl := &mockEngineController{}
	sched := scheduler.NewScheduler(d, ctrl)
	return &App{
		DB: d, Config: cfg, Scheduler: sched, Hub: NewWsHub(),
		IsRunning:               func() bool { return false },
		GetDownloadStreams:      func() int { return 0 },
		GetUploadStreams:        func() int { return 0 },
		GetSessionStart:         func() time.Time { return time.Now() },
		GetSessionDownloadBytes: func() int64 { return 0 },
		GetSessionUploadBytes:   func() int64 { return 0 },
		GetCurrentDownloadBps:   func() int64 { return 0 },
		GetCurrentUploadBps:     func() int64 { return 0 },
		GetServerHealth:         func() interface{} { return []interface{}{} },
		GetUploadServerHealth:   func() interface{} { return []interface{}{} },
		GetUpdateStatus:         func() interface{} { return map[string]interface{}{"dockerAvailable": false} },
		GetUpdateHistory:        func() interface{} { return []interface{}{} },
	}
}

// ---------- handler tests ----------

func TestHandleStatus_ReturnsJSON(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec := httptest.NewRecorder()

	app.HandleStatus(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Fatalf("expected application/json, got %q", ct)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if _, ok := body["running"]; !ok {
		t.Fatal("response missing 'running' field")
	}
}

func TestHandleGetSettings_ReturnsDefaults(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()

	app.HandleGetSettings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if mode, ok := body["uploadMode"]; !ok {
		t.Fatal("response missing 'uploadMode' field")
	} else if mode != "http" {
		t.Fatalf("expected uploadMode='http', got %q", mode)
	}
}

func TestHandleGetSchedules_Empty(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/schedules", nil)
	rec := httptest.NewRecorder()

	app.HandleGetSchedules(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body []interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("expected JSON array: %v", err)
	}
	if len(body) != 0 {
		t.Fatalf("expected empty array, got %d elements", len(body))
	}
}

func TestHandleCreateSchedule_Valid(t *testing.T) {
	app := testApp(t)
	payload := map[string]interface{}{
		"daysOfWeek":   []int{1, 2, 3, 4, 5},
		"startTime":    "09:00",
		"endTime":      "17:00",
		"downloadMbps": 100,
		"uploadMbps":   50,
		"enabled":      true,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/schedules", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	app.HandleCreateSchedule(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if _, ok := resp["id"]; !ok {
		t.Fatal("response missing 'id' field")
	}
}

func TestHandleCreateSchedule_InvalidBody(t *testing.T) {
	app := testApp(t)
	payload := map[string]interface{}{
		"daysOfWeek":   []int{},
		"startTime":    "09:00",
		"endTime":      "17:00",
		"downloadMbps": 100,
		"uploadMbps":   50,
		"enabled":      true,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/schedules", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	app.HandleCreateSchedule(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleUsage_ReturnsJSON(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/usage", nil)
	rec := httptest.NewRecorder()

	app.HandleUsage(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Fatalf("expected application/json, got %q", ct)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	// Should contain period keys
	for _, key := range []string{"session", "today", "month", "allTime"} {
		if _, ok := body[key]; !ok {
			t.Errorf("response missing %q field", key)
		}
	}
}

func TestHandleServerHealth_ReturnsArray(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/server-health", nil)
	rec := httptest.NewRecorder()

	app.HandleServerHealth(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body []interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("expected JSON array: %v", err)
	}
}

// ---------- validation helper tests ----------

func TestValidateAbsoluteURL_Valid(t *testing.T) {
	if err := validateAbsoluteURL("url", "https://example.com"); err != nil {
		t.Fatalf("expected no error for https://example.com, got: %v", err)
	}
	if err := validateAbsoluteURL("url", "http://example.com/path"); err != nil {
		t.Fatalf("expected no error for http://example.com/path, got: %v", err)
	}
}

func TestValidateAbsoluteURL_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		value string
	}{
		{"not a url", "not-a-url"},
		{"ftp scheme", "ftp://example.com"},
		{"relative path", "/relative"},
		{"empty string", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateAbsoluteURL("url", tc.value); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.value)
			}
		})
	}
}

func TestValidateMin(t *testing.T) {
	if err := validateMin("field", 5, 1); err != nil {
		t.Fatalf("5 >= 1 should pass, got: %v", err)
	}
	if err := validateMin("field", 1, 1); err != nil {
		t.Fatalf("1 >= 1 should pass, got: %v", err)
	}
	if err := validateMin("field", 0, 1); err == nil {
		t.Fatal("0 >= 1 should fail, got nil")
	}
}

func TestValidateRange(t *testing.T) {
	if err := validateRange("field", 50, 1, 100); err != nil {
		t.Fatalf("50 in [1,100] should pass, got: %v", err)
	}
	if err := validateRange("field", 1, 1, 100); err != nil {
		t.Fatalf("1 in [1,100] should pass, got: %v", err)
	}
	if err := validateRange("field", 100, 1, 100); err != nil {
		t.Fatalf("100 in [1,100] should pass, got: %v", err)
	}
	if err := validateRange("field", 0, 1, 100); err == nil {
		t.Fatal("0 in [1,100] should fail, got nil")
	}
	if err := validateRange("field", 101, 1, 100); err == nil {
		t.Fatal("101 in [1,100] should fail, got nil")
	}
}

func TestValidateUploadMode(t *testing.T) {
	for _, mode := range []string{"s3", "http", "local"} {
		if err := validateUploadMode(mode); err != nil {
			t.Fatalf("mode %q should be valid, got: %v", mode, err)
		}
	}
	if err := validateUploadMode("ftp"); err == nil {
		t.Fatal("mode 'ftp' should be invalid, got nil")
	}
}

func TestValidateAutoUpdateSchedule(t *testing.T) {
	// Valid schedules with enabled=true
	for _, sched := range []string{"daily", "weekly", "monthly"} {
		if err := validateAutoUpdateSchedule(true, sched); err != nil {
			t.Fatalf("enabled=true, schedule=%q should pass, got: %v", sched, err)
		}
	}
	// Empty schedule with enabled=true should fail
	if err := validateAutoUpdateSchedule(true, ""); err == nil {
		t.Fatal("enabled=true, schedule='' should fail, got nil")
	}
	// Empty schedule with enabled=false should pass
	if err := validateAutoUpdateSchedule(false, ""); err != nil {
		t.Fatalf("enabled=false, schedule='' should pass, got: %v", err)
	}
	// Invalid schedule string
	if err := validateAutoUpdateSchedule(true, "biweekly"); err == nil {
		t.Fatal("schedule='biweekly' should be invalid, got nil")
	}
}

func TestHandleUnblockUploadServer(t *testing.T) {
	app := &App{
		UnblockUploadServer: func(url string) bool { return url == "http://a.com" },
	}
	body := `{"url":"http://a.com"}`
	req := httptest.NewRequest("POST", "/api/upload-unblock", strings.NewReader(body))
	w := httptest.NewRecorder()
	app.HandleUnblockUploadServer(w, req)
	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandleUnblockAllUploads(t *testing.T) {
	app := &App{
		UnblockAllUploads: func() int { return 3 },
	}
	req := httptest.NewRequest("POST", "/api/upload-unblock-all", nil)
	w := httptest.NewRecorder()
	app.HandleUnblockAllUploads(w, req)
	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandleSpeedtestHistory_Empty(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/speedtest-history", nil)
	rec := httptest.NewRecorder()

	app.HandleSpeedtestHistory(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body []interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("expected JSON array: %v", err)
	}
	if len(body) != 0 {
		t.Fatalf("expected empty array, got %d elements", len(body))
	}
}

func TestHandleSpeedtestHistory_WithData(t *testing.T) {
	app := testApp(t)

	// Insert test data.
	_, err := app.DB.Exec(
		`INSERT INTO speedtest_history (timestamp, download_mbps, upload_mbps, streams)
		 VALUES ('2026-04-01T12:00:00Z', 940.5, 450.2, 16)`)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/speedtest-history", nil)
	rec := httptest.NewRecorder()

	app.HandleSpeedtestHistory(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body []map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(body))
	}
	if body[0]["downloadMbps"] != 940.5 {
		t.Errorf("expected downloadMbps=940.5, got %v", body[0]["downloadMbps"])
	}
	if body[0]["uploadMbps"] != 450.2 {
		t.Errorf("expected uploadMbps=450.2, got %v", body[0]["uploadMbps"])
	}
}

func TestHandleDailyUsage_Empty(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/usage/daily", nil)
	rec := httptest.NewRecorder()

	app.HandleDailyUsage(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body []interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("expected JSON array: %v", err)
	}
	if len(body) != 0 {
		t.Fatalf("expected empty array, got %d elements", len(body))
	}
}

func TestHandleDailyUsage_WithData(t *testing.T) {
	app := testApp(t)

	// Insert throughput_history rows for today.
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := app.DB.Exec(
		`INSERT INTO throughput_history (timestamp, download_bytes, upload_bytes) VALUES (?, 1000000, 500000)`,
		now,
	)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/usage/daily?days=7", nil)
	rec := httptest.NewRecorder()

	app.HandleDailyUsage(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body []map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(body))
	}
	if body[0]["downloadBytes"] != float64(1000000) {
		t.Errorf("expected downloadBytes=1000000, got %v", body[0]["downloadBytes"])
	}
	if body[0]["uploadBytes"] != float64(500000) {
		t.Errorf("expected uploadBytes=500000, got %v", body[0]["uploadBytes"])
	}
}

// ---------- settings secret handling & round-trip ----------

const testAppKey = "K005realSecretValue"

func settingsAppWithB2(t *testing.T) *App {
	t.Helper()
	app := testApp(t)
	if err := app.Config.Update(func(c *config.Snapshot) error {
		c.B2KeyID = "005keyid"
		c.B2AppKey = testAppKey
		return nil
	}); err != nil {
		t.Fatalf("seed b2 creds: %v", err)
	}
	return app
}

func getSettingsBody(t *testing.T, app *App) map[string]interface{} {
	t.Helper()
	rr := httptest.NewRecorder()
	app.HandleGetSettings(rr, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/settings = %d, want 200", rr.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode settings: %v", err)
	}
	return body
}

func putSettings(t *testing.T, app *App, payload interface{}) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	app.HandleUpdateSettings(rr, req)
	return rr
}

// GET /api/settings must not hand the B2 application key to an unauthenticated
// caller. Every endpoint on this service is public.
func TestGetSettingsRedactsB2AppKey(t *testing.T) {
	app := settingsAppWithB2(t)
	body := getSettingsBody(t, app)

	if got := body["b2AppKey"]; got == testAppKey {
		t.Errorf("GET /api/settings leaked the B2 application key: %v", got)
	}
	if !strings.Contains(string(mustJSON(t, body)), "b2AppKey") {
		t.Errorf("b2AppKey field should still be present (redacted), so the UI can render it")
	}

	// Asserts GET is non-destructive. Snapshot is returned by value, so this
	// currently cannot fail for a string field — it pins the invariant rather
	// than catching a live regression.
	if got := app.Config.Get().B2AppKey; got != testAppKey {
		t.Fatalf("GET mutated stored config: B2AppKey is now %q, want %q", got, testAppKey)
	}
}

// The UI reloads settings and posts them back verbatim (Settings.tsx
// handleTestConnection). Redaction must therefore never overwrite the stored
// secret with its own placeholder.
func TestUpdateSettingsPreservesRedactedSecret(t *testing.T) {
	app := settingsAppWithB2(t)
	body := getSettingsBody(t, app)

	rr := putSettings(t, app, map[string]interface{}{"b2AppKey": body["b2AppKey"]})
	if rr.Code != http.StatusOK {
		t.Fatalf("PUT redacted key = %d (%s), want 200", rr.Code, rr.Body.String())
	}
	if got := app.Config.Get().B2AppKey; got != testAppKey {
		t.Errorf("stored B2AppKey = %q, want it left untouched as %q", got, testAppKey)
	}
}

// A real new secret must still be written.
func TestUpdateSettingsStoresNewSecret(t *testing.T) {
	app := settingsAppWithB2(t)
	rr := putSettings(t, app, map[string]interface{}{"b2AppKey": "K005brandNewKey"})
	if rr.Code != http.StatusOK {
		t.Fatalf("PUT new key = %d (%s), want 200", rr.Code, rr.Body.String())
	}
	if got := app.Config.Get().B2AppKey; got != "K005brandNewKey" {
		t.Errorf("stored B2AppKey = %q, want %q", got, "K005brandNewKey")
	}
}

// Read-modify-write is the obvious way to use this API. Today GET returns
// fields (webPort, measuredDownloadMbps, ...) that PUT rejects outright, so
// posting back what you just fetched is a 400.
func TestUpdateSettingsAcceptsItsOwnGetResponse(t *testing.T) {
	app := settingsAppWithB2(t)
	body := getSettingsBody(t, app)

	rr := putSettings(t, app, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET->PUT round-trip = %d (%s), want 200", rr.Code, rr.Body.String())
	}
	if got := app.Config.Get().B2AppKey; got != testAppKey {
		t.Errorf("round-trip clobbered the secret: got %q, want %q", got, testAppKey)
	}
}

// A genuinely unknown field should still be rejected, but the message has to
// say which one — "invalid request body" is undebuggable.
func TestUpdateSettingsNamesUnknownField(t *testing.T) {
	app := testApp(t)
	rr := putSettings(t, app, map[string]interface{}{"totallyMadeUpField": 1})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("PUT unknown field = %d, want 400", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "totallyMadeUpField") {
		t.Errorf("error %q should name the offending field", rr.Body.String())
	}
}

func mustJSON(t *testing.T, v interface{}) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}
