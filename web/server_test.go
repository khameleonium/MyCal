package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"mycalendar/calendar"
	"mycalendar/config"
	"mycalendar/models"
)

func newTestServer(t *testing.T) (*Server, *calendar.Service, string) {
	t.Helper()
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	cfg := config.DefaultConfig()
	cfgPath := filepath.Join(dir, config.ConfigFile)

	// Add sample seed sessions
	_ = svc.Add(models.Session{
		ID:       "20261104100000",
		Time:     "10:00",
		Name:     "Утренняя тренировка",
		Type:     "Стрельба из лука",
		Duration: 60,
		Status:   "Активно",
		Notes:    "Тестовая запись",
	})
	_ = svc.Add(models.Session{
		ID:       "20261104140000",
		Time:     "14:00",
		Name:     "Метание",
		Type:     "Метание ножей",
		Duration: 45,
		Status:   "Пропущено",
		Notes:    "",
	})
	_ = svc.Save(context.Background())

	srv := NewServer(svc, cfg, cfgPath, "v2.5.0-test")
	return srv, svc, dir
}

func TestStaticFrontendServed(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Index HTML
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /: got status %d, want 200", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("MyCal Web Dashboard")) {
		t.Errorf("GET /: response does not contain title")
	}
	for _, preset := range []string{"Сейчас", "06:00", "09:00", "12:00", "15:00", "18:00", "21:00", "00:00"} {
		if !bytes.Contains(rec.Body.Bytes(), []byte(preset)) {
			t.Errorf("GET /: response does not contain time preset %q", preset)
		}
	}

	// 2. CSS
	req = httptest.NewRequest(http.MethodGet, "/style.css", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /style.css: got status %d, want 200", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("--bg-app")) {
		t.Errorf("GET /style.css: response does not contain CSS variables")
	}

	// 3. JS
	req = httptest.NewRequest(http.MethodGet, "/app.js", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /app.js: got status %d, want 200", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("selectNewStatus")) {
		t.Errorf("GET /app.js: response does not contain client functions")
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("savePeriodState")) {
		t.Errorf("GET /app.js: response does not contain savePeriodState")
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("restoreSavedPeriod")) {
		t.Errorf("GET /app.js: response does not contain restoreSavedPeriod")
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("mycal_period_state")) {
		t.Errorf("GET /app.js: response does not contain mycal_period_state localStorage key")
	}
}

func TestGetSessionsAPI(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions: got %d", rec.Code)
	}

	var res struct {
		Sessions     []models.Session `json:"sessions"`
		Count        int              `json:"count"`
		TotalMinutes int              `json:"total_minutes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}

	if res.Count != 2 {
		t.Errorf("expected 2 sessions, got %d", res.Count)
	}
	if res.TotalMinutes != 105 {
		t.Errorf("expected 105 minutes, got %d", res.TotalMinutes)
	}
}

func TestRangeAndRefQueryAPI(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. InRange match
	req := httptest.NewRequest(http.MethodGet, "/api/sessions?start=2026-11-01&end=2026-11-10", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions?start...: got %d", rec.Code)
	}
	var res1 struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res1)
	if res1.Count != 2 {
		t.Errorf("expected 2 in range, got %d", res1.Count)
	}

	// 2. Filter by status
	reqStatus := httptest.NewRequest(http.MethodGet, "/api/sessions?status=Активно", nil)
	recStatus := httptest.NewRecorder()
	handler.ServeHTTP(recStatus, reqStatus)
	var resStatus struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(recStatus.Body.Bytes(), &resStatus)
	if resStatus.Count != 1 {
		t.Errorf("expected 1 active session, got %d", resStatus.Count)
	}

	// 3. Multi-criteria: type + status + duration
	reqMulti := httptest.NewRequest(http.MethodGet, "/api/sessions?type=Стрельба%20из%20лука&status=Активно&min_dur=50", nil)
	recMulti := httptest.NewRecorder()
	handler.ServeHTTP(recMulti, reqMulti)
	var resMulti struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(recMulti.Body.Bytes(), &resMulti)
	if resMulti.Count != 1 {
		t.Errorf("expected 1 session matching multi-filter, got %d", resMulti.Count)
	}

	// 4. Multi-criteria non-matching
	reqNone := httptest.NewRequest(http.MethodGet, "/api/sessions?type=Стрельба%20из%20лука&status=Пропущено", nil)
	recNone := httptest.NewRecorder()
	handler.ServeHTTP(recNone, reqNone)
	var resNone struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(recNone.Body.Bytes(), &resNone)
	if resNone.Count != 0 {
		t.Errorf("expected 0 sessions matching conflicting filters, got %d", resNone.Count)
	}

	// 4b. Explicit none matching (all types or statuses deselected)
	reqAllDeselected := httptest.NewRequest(http.MethodGet, "/api/sessions?type=__none__", nil)
	recAllDeselected := httptest.NewRecorder()
	handler.ServeHTTP(recAllDeselected, reqAllDeselected)
	var resDeselected struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(recAllDeselected.Body.Bytes(), &resDeselected)
	if resDeselected.Count != 0 {
		t.Errorf("expected 0 sessions when type=__none__, got %d", resDeselected.Count)
	}

	// 4c. Separate visibility vs stats: hide from feed (type=__none__) but count in stats (stats_type=Стрельба из лука)
	reqHideFeedCountStats := httptest.NewRequest(http.MethodGet, "/api/sessions?period=all&type=__none__&stats_type=Стрельба%20из%20лука", nil)
	recHideFeedCountStats := httptest.NewRecorder()
	handler.ServeHTTP(recHideFeedCountStats, reqHideFeedCountStats)
	var resHideFeed struct {
		Sessions      []models.Session `json:"sessions"`
		Count         int              `json:"count"`
		ExcludedCount int              `json:"excluded_count"`
		TotalHours    float64          `json:"total_hours"`
	}
	_ = json.Unmarshal(recHideFeedCountStats.Body.Bytes(), &resHideFeed)
	if len(resHideFeed.Sessions) != 0 {
		t.Errorf("expected 0 sessions visible in feed, got %d", len(resHideFeed.Sessions))
	}
	if resHideFeed.Count != 1 || resHideFeed.TotalHours <= 0 {
		t.Errorf("expected 1 session counted in stats with >0 hours, got count=%d, hours=%.1f", resHideFeed.Count, resHideFeed.TotalHours)
	}

	// 5. InRange outside
	req = httptest.NewRequest(http.MethodGet, "/api/sessions?start=2026-12-01&end=2026-12-31", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var res2 struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res2)
	if res2.Count != 0 {
		t.Errorf("expected 0 sessions in Dec range, got %d", res2.Count)
	}

	// 3. Month with ref
	req = httptest.NewRequest(http.MethodGet, "/api/sessions?period=month&ref=2026-11-15", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var res3 struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res3)
	if res3.Count != 2 {
		t.Errorf("expected 2 sessions for Nov ref, got %d", res3.Count)
	}
}

func TestQuickStatusUpdate(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	body := bytes.NewBufferString(`{"status": "Отменено"}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/sessions/20261104100000/status", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH status: got %d, body: %s", rec.Code, rec.Body.String())
	}

	sess, ok := svc.ByID("20261104100000")
	if !ok || sess.Status != "Отменено" {
		t.Errorf("status not updated on disk: got %s, want Отменено", sess.Status)
	}
}

func TestQuickFieldUpdate(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	// Update name
	body := bytes.NewBufferString(`{"field": "name", "value": "Новая стрельба"}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/sessions/20261104100000/field", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH field: got %d", rec.Code)
	}

	sess, _ := svc.ByID("20261104100000")
	if sess.Name != "Новая стрельба" {
		t.Errorf("name not updated: got %s", sess.Name)
	}
}

func TestCreateAndRepeatSessionAPI(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	payload := `{
		"date": "2026-11-05",
		"time": "15:30",
		"name": "Новая серия",
		"type": "Стрельба из лука",
		"duration": 45,
		"notes": "тест серии",
		"status": "Активно",
		"repeat": "d",
		"repeat_until": "2026-11-07"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions: got %d, body: %s", rec.Code, rec.Body.String())
	}

	var res struct {
		Ok       bool   `json:"ok"`
		Count    int    `json:"count"`
		SeriesID string `json:"series_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}

	if !res.Ok || res.Count != 3 {
		t.Errorf("expected 3 sessions in daily series 05->07, got %d", res.Count)
	}

	series := svc.BySeries(res.SeriesID)
	if len(series) != 3 {
		t.Errorf("expected 3 sessions in service, got %d", len(series))
	}

	// Test repeating on specific days of week: Mon, Tue, Fri (1, 2, 5) with lenient time "1 00"
	payloadDays := `{
		"date": "2026-11-02",
		"time": "1 00",
		"name": "Тренировка Пн Вт Пт",
		"type": "Спорт",
		"duration": 60,
		"repeat": "w",
		"repeat_days": [1, 2, 5],
		"repeat_until": "2026-11-13"
	}`
	req = httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(payloadDays))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST repeat_days: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var resDays struct {
		Ok       bool   `json:"ok"`
		Count    int    `json:"count"`
		SeriesID string `json:"series_id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resDays)
	// Initial on Nov 2 (Mon), then Nov 3 (Tue), Nov 6 (Fri), Nov 9 (Mon), Nov 10 (Tue), Nov 13 (Fri) -> Total 6
	if resDays.Count != 6 {
		t.Errorf("expected 6 sessions in week days series, got %d", resDays.Count)
	}
	seriesDays := svc.BySeries(resDays.SeriesID)
	if len(seriesDays) != 6 {
		t.Errorf("expected 6 sessions in service, got %d", len(seriesDays))
	}
	if len(seriesDays) > 0 && seriesDays[0].Time != "01:00" {
		t.Errorf("expected lenient time '1 00' to be parsed as '01:00', got %s", seriesDays[0].Time)
	}

	// Test creating a session with no_stats=true and custom color
	payloadColor := `{
		"date": "2026-11-20",
		"time": "15:00",
		"name": "Запись с подсветкой и без учёта",
		"type": "Особое",
		"duration": 45,
		"no_stats": true,
		"color": "#ef4444"
	}`
	req = httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(payloadColor))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST no_stats and color: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var resColor struct {
		Session models.Session `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resColor)
	if !resColor.Session.NoStats || resColor.Session.Color != "#ef4444" {
		t.Errorf("expected NoStats=true, Color=#ef4444, got %+v", resColor.Session)
	}
}

func TestDeleteSessionAPI(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodDelete, "/api/sessions/20261104140000", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE: got %d", rec.Code)
	}

	if _, ok := svc.ByID("20261104140000"); ok {
		t.Errorf("session was not deleted")
	}
}

func TestDuplicateSessionAPI(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodPost, "/api/sessions/20261104100000/duplicate", bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicate: got %d", rec.Code)
	}

	var res struct {
		Ok      bool           `json:"ok"`
		Session models.Session `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res)

	if !res.Ok || res.Session.ID == "20261104100000" {
		t.Errorf("duplicate failed or generated identical ID: %+v", res.Session)
	}

	if svc.Count() != 3 {
		t.Errorf("expected 3 sessions, got %d", svc.Count())
	}
}

func TestCashAndBatchOperationsAPI(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Create with Cash "0001.0"
	body := bytes.NewBufferString(`{
		"date": "2026-11-04",
		"time": "18:00",
		"name": "Платная тренировка",
		"type": "Стрельба",
		"duration": 60,
		"cash": "0001.0"
	}`)
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions: got %d", rec.Code)
	}
	var created struct {
		Session models.Session `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.Session.Cash != 1.0 {
		t.Errorf("expected cash 1.0 from '0001.0', got %v", created.Session.Cash)
	}

	// 2. Batch update field "cash"
	batchBody := bytes.NewBufferString(`{
		"ids": ["20261104100000", "20261104140000"],
		"field": "cash",
		"value": "00250.5"
	}`)
	req = httptest.NewRequest(http.MethodPatch, "/api/sessions/batch", batchBody)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch PATCH: got %d", rec.Code)
	}

	s1, _ := svc.ByID("20261104100000")
	s2, _ := svc.ByID("20261104140000")
	if s1.Cash != 250.5 || s2.Cash != 250.5 {
		t.Errorf("batch cash update failed: s1=%v, s2=%v", s1.Cash, s2.Cash)
	}

	// 3. Batch delete
	delBody := bytes.NewBufferString(`{
		"ids": ["20261104100000", "20261104140000"]
	}`)
	req = httptest.NewRequest(http.MethodDelete, "/api/sessions/batch", delBody)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch DELETE: got %d", rec.Code)
	}
	if _, ok := svc.ByID("20261104100000"); ok {
		t.Errorf("session 1 was not batch deleted")
	}

	// 4. Test cash_mode filter in GET /api/sessions
	_ = svc.Add(models.Session{
		ID:       "20261104190000",
		Time:     "19:00",
		Name:     "Расход на закупку",
		Type:     "Расход",
		Duration: 30,
		Cash:     -500,
	})
	_ = svc.Save(context.Background())

	// Test cash_mode=negative
	req = httptest.NewRequest(http.MethodGet, "/api/sessions?period=all&cash_mode=negative", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET cash_mode=negative: got %d", rec.Code)
	}
	var resNeg struct {
		Sessions []models.Session `json:"sessions"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resNeg)
	if len(resNeg.Sessions) != 1 || resNeg.Sessions[0].Cash != -500 {
		t.Errorf("expected 1 session with cash -500, got %d", len(resNeg.Sessions))
	}

	// Test cash_mode=positive
	req = httptest.NewRequest(http.MethodGet, "/api/sessions?period=all&cash_mode=positive", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET cash_mode=positive: got %d", rec.Code)
	}
	var resPos struct {
		Sessions []models.Session `json:"sessions"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resPos)
	if len(resPos.Sessions) != 1 || resPos.Sessions[0].Cash != 1.0 {
		t.Errorf("expected 1 session with cash 1.0, got %d", len(resPos.Sessions))
	}
}

func TestTypesAndStatusesAPI(t *testing.T) {
	server, _, _ := newTestServer(t)
	handler := server.Routes()

	// 1. Initial types
	req := httptest.NewRequest(http.MethodGet, "/api/types", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/types: got %d", rec.Code)
	}

	// 2. Add custom type
	body := bytes.NewBufferString(`{"types": ["Шахматы", "Йога"]}`)
	req = httptest.NewRequest(http.MethodPost, "/api/types", body)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/types: got %d", rec.Code)
	}
	if !containsStr(server.svc.AvailableTypes(server.cfg.CustomTypes, server.cfg.ExcludedTypes), "Шахматы") {
		t.Errorf("expected 'Шахматы' in available types")
	}

	// 3. Delete type
	req = httptest.NewRequest(http.MethodDelete, "/api/types/Шахматы", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/types/Шахматы: got %d", rec.Code)
	}
	if containsStr(server.svc.AvailableTypes(server.cfg.CustomTypes, server.cfg.ExcludedTypes), "Шахматы") {
		t.Errorf("expected 'Шахматы' to be excluded from available types")
	}

	// 4. Add custom status
	stBody := bytes.NewBufferString(`{"statuses": ["В ожидании"]}`)
	req = httptest.NewRequest(http.MethodPost, "/api/statuses", stBody)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/statuses: got %d", rec.Code)
	}
	if !containsStr(server.svc.AvailableStatuses(server.cfg.CustomStatuses, server.cfg.ExcludedStatuses), "В ожидании") {
		t.Errorf("expected 'В ожидании' in available statuses")
	}

	// 5. Delete status
	req = httptest.NewRequest(http.MethodDelete, "/api/statuses/В%20ожидании", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/statuses: got %d", rec.Code)
	}
	if containsStr(server.svc.AvailableStatuses(server.cfg.CustomStatuses, server.cfg.ExcludedStatuses), "В ожидании") {
		t.Errorf("expected 'В ожидании' to be excluded from available statuses")
	}

	// 6. Test Sessions sorting API (?sort=name&order=asc)
	req = httptest.NewRequest(http.MethodGet, "/api/sessions?sort=name&order=asc", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions?sort=name: got %d", rec.Code)
	}
	var resp struct {
		Sessions []models.Session `json:"sessions"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Sessions) >= 2 {
		// "Метание" should come before "Утренняя тренировка"
		if resp.Sessions[0].Name != "Метание" {
			t.Errorf("expected sorted session 'Метание' first, got %q", resp.Sessions[0].Name)
		}
	}
}

func containsStr(arr []string, s string) bool {
	for _, x := range arr {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

func TestConfigDataPathPreservationAndSwitching(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// Initial data path
	initDir := srv.svc.DataDir()
	srv.cfg.DataPath = initDir

	// 1. Send config update without data_path (e.g. from UI saving duration only)
	body := bytes.NewBufferString(`{"default_duration": 45}`)
	req := httptest.NewRequest(http.MethodPost, "/api/config", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/config: got %d", rec.Code)
	}

	if srv.cfg.DataPath != initDir {
		t.Fatalf("expected data_path preserved as %q, got %q", initDir, srv.cfg.DataPath)
	}

	// 2. Change data_path to a new directory with a session
	newDir := t.TempDir()
	newSvc, err := calendar.NewService(context.Background(), newDir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	err = newSvc.Add(models.Session{
		ID:       "20261105120000",
		Time:     "12:00",
		Name:     "Второй каталог",
		Type:     "Работа",
		Duration: 60,
		Status:   "Активно",
	})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := newSvc.Save(context.Background()); err != nil {
		t.Fatalf("Save: %v", err)
	}

	body = bytes.NewBufferString(fmt.Sprintf(`{"data_path": %q}`, newDir))
	req = httptest.NewRequest(http.MethodPost, "/api/config", body)
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/config with new path: got %d", rec.Code)
	}

	if srv.cfg.DataPath != newDir {
		t.Fatalf("expected srv.cfg.DataPath updated to %q, got %q", newDir, srv.cfg.DataPath)
	}
	if srv.svc.DataDir() != newDir {
		t.Fatalf("expected srv.svc.DataDir() updated to %q, got %q", newDir, srv.svc.DataDir())
	}

	// Verify GET /api/sessions returns the session from newDir
	req = httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions: got %d", rec.Code)
	}
	var res struct {
		Sessions []models.Session `json:"sessions"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&res)
	found := false
	for _, s := range res.Sessions {
		if s.Name == "Второй каталог" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected to find 'Второй каталог' session from new data path, got %v", res.Sessions)
	}
}

func TestUpdateFieldValidationAndCalendarSplitPreservesSessions(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Invalid time via PATCH /api/sessions/{id}/field must return 400
	body := bytes.NewBufferString(`{"field":"time","value":"not-a-time"}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/sessions/20261104100000/field", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid time, got %d", rec.Code)
	}

	// 2. Non-positive duration via PATCH /api/sessions/{id}/field must return 400
	body = bytes.NewBufferString(`{"field":"duration","value":-15}`)
	req = httptest.NewRequest(http.MethodPatch, "/api/sessions/20261104100000/field", body)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on negative duration, got %d", rec.Code)
	}

	// 3. Switching split_mode via POST /api/calendars preserves existing sessions
	body = bytes.NewBufferString(`{"action":"select","key":"","split_mode":"year"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/calendars", body)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/calendars split_mode=year: got %d (%s)", rec.Code, rec.Body.String())
	}
	if srv.svc.Count() != 2 {
		t.Fatalf("expected 2 sessions preserved after split_mode switch, got %d", srv.svc.Count())
	}
}

func TestWebUndoMoveImportExportAndEmptyStatus(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Update session with empty status "" -> must remain "" (not overwritten with "Активно")
	body := bytes.NewBufferString(`{"date":"2026-11-04","time":"10:00","name":"Без статуса","type":"Стрельба из лука","duration":60,"status":""}`)
	req := httptest.NewRequest(http.MethodPut, "/api/sessions/20261104100000", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/sessions/20261104100000 with empty status: got %d (%s)", rec.Code, rec.Body.String())
	}
	updated, ok := srv.svc.ByID("20261104100000")
	if !ok || updated.Status != "" {
		t.Fatalf("expected empty status \"\" after PUT, got %q", updated.Status)
	}

	// 2. Undo via POST /api/undo restores previous status ("Активно")
	req = httptest.NewRequest(http.MethodPost, "/api/undo", bytes.NewBufferString(`{}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/undo: got %d (%s)", rec.Code, rec.Body.String())
	}
	restored, _ := srv.svc.ByID("20261104100000")
	if restored.Status != "Активно" {
		t.Fatalf("expected status restored to 'Активно' after undo, got %q", restored.Status)
	}

	// 3. Export CSV via POST /api/export?download=true
	req = httptest.NewRequest(http.MethodPost, "/api/export?download=true", bytes.NewBufferString(`{"ids":["20261104100000"]}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Утренняя тренировка") {
		t.Fatalf("POST /api/export failed: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// 4. Import CSV via POST /api/import with deduplication
	csvPayload := `{"format":"csv","content":"Дата;Время;Наименование;Тип;Длительность_мин;Кэш;Статус;Повторение;Комментарии\n04.11.2026;10:00;Утренняя тренировка;Стрельба из лука;60;0;Активно;Одиночная;\n09.11.2026;15:00;Импортированная;Йога;45;0;~пусто~;Одиночная;Тест"}`
	req = httptest.NewRequest(http.MethodPost, "/api/import", bytes.NewBufferString(csvPayload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/import: got %d (%s)", rec.Code, rec.Body.String())
	}
	var impRes struct {
		Imported int `json:"imported"`
		Skipped  int `json:"skipped"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&impRes)
	if impRes.Imported != 1 || impRes.Skipped != 1 {
		t.Fatalf("expected Imported=1, Skipped=1, got %+v", impRes)
	}

	// 5. Move session to another calendar via POST /api/sessions/move
	moveBody := bytes.NewBufferString(`{"ids":["20261104100000"],"target_calendar":"work"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/move", moveBody)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/sessions/move: got %d (%s)", rec.Code, rec.Body.String())
	}
	if _, stillHere := srv.svc.ByID("20261104100000"); stillHere {
		t.Fatalf("expected session 20261104100000 moved out of default calendar")
	}
}

func TestWebLANBindingAndConfig(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	if srv.effectiveHost() != "127.0.0.1" {
		t.Fatalf("expected default effectiveHost 127.0.0.1, got %q", srv.effectiveHost())
	}

	// Enable WebLAN via POST /api/config
	body := bytes.NewBufferString(`{"web_lan":true,"web_port":8099}`)
	req := httptest.NewRequest(http.MethodPost, "/api/config", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/config web_lan=true: got %d (%s)", rec.Code, rec.Body.String())
	}
	if !srv.cfg.WebLAN {
		t.Fatalf("expected srv.cfg.WebLAN == true after POST /api/config")
	}
	if srv.effectiveHost() != "0.0.0.0" {
		t.Fatalf("expected effectiveHost 0.0.0.0 when WebLAN is true, got %q", srv.effectiveHost())
	}

	// Explicit SetHost overrides config
	srv.SetHost("127.0.0.1")
	if srv.effectiveHost() != "127.0.0.1" {
		t.Fatalf("expected SetHost override 127.0.0.1, got %q", srv.effectiveHost())
	}
	srv.SetHost("0.0.0.0")
	ln, port, err := srv.listenOnAvailablePort(srv.effectiveHost(), 18950)
	if err != nil {
		t.Fatalf("listenOnAvailablePort(0.0.0.0) failed: %v", err)
	}
	defer ln.Close()
	if port < 18950 {
		t.Fatalf("unexpected port: %d", port)
	}
}

func TestWebSeriesFollowingDeleteAndUpdate(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Create 4 daily sessions: 2026-07-01 to 2026-07-04
	payload := `{
		"date": "2026-07-01",
		"time": "11:00",
		"name": "Серия Тест",
		"type": "Стрельба из лука",
		"duration": 40,
		"repeat": "d",
		"repeat_until": "2026-07-04"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions: got %d, body: %s", rec.Code, rec.Body.String())
	}

	var createRes struct {
		SeriesID string `json:"series_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createRes); err != nil {
		t.Fatal(err)
	}

	series := svc.BySeries(createRes.SeriesID)
	if len(series) != 4 {
		t.Fatalf("expected 4 sessions in series, got %d", len(series))
	}
	sess1 := series[0]
	sess2 := series[1]
	sess3 := series[2]
	sess4 := series[3]

	// 2. PUT /api/sessions/{id} with series_scope: "following" on sess3
	updatePayload := `{
		"date": "` + sess3.Date() + `",
		"time": "11:00",
		"name": "Серия Обновлена",
		"type": "Стрельба из лука",
		"duration": 55,
		"series_scope": "following"
	}`
	reqUp := httptest.NewRequest(http.MethodPut, "/api/sessions/"+sess3.ID, bytes.NewBufferString(updatePayload))
	recUp := httptest.NewRecorder()
	handler.ServeHTTP(recUp, reqUp)
	if recUp.Code != http.StatusOK {
		t.Fatalf("PUT /api/sessions/%s following: got %d (%s)", sess3.ID, recUp.Code, recUp.Body.String())
	}

	// Verify sess1 & sess2 retained original duration 40 & original series
	s1, _ := svc.ByID(sess1.ID)
	s2, _ := svc.ByID(sess2.ID)
	if s1.Duration != 40 || s1.SeriesID != createRes.SeriesID {
		t.Errorf("s1 altered unexpectedly: %+v", s1)
	}
	if s2.Duration != 40 || s2.SeriesID != createRes.SeriesID {
		t.Errorf("s2 altered unexpectedly: %+v", s2)
	}

	// Verify sess3 & sess4 got 55 min & branched series
	s3, _ := svc.ByID(sess3.ID)
	s4, _ := svc.ByID(sess4.ID)
	if s3.Duration != 55 || s3.SeriesID != sess3.ID {
		t.Errorf("s3 not updated/branched: %+v", s3)
	}
	if s4.Duration != 55 || s4.SeriesID != sess3.ID {
		t.Errorf("s4 not updated/branched: %+v", s4)
	}

	// 3. DELETE /api/sessions/{id}?scope=following on sess3
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/sessions/"+sess3.ID+"?scope=following", nil)
	recDel := httptest.NewRecorder()
	handler.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusOK {
		t.Fatalf("DELETE /api/sessions/%s?scope=following: got %d (%s)", sess3.ID, recDel.Code, recDel.Body.String())
	}

	if _, ok := svc.ByID(sess3.ID); ok {
		t.Errorf("sess3 should be deleted")
	}
	if _, ok := svc.ByID(sess4.ID); ok {
		t.Errorf("sess4 should be deleted")
	}
	if _, ok := svc.ByID(sess1.ID); !ok {
		t.Errorf("sess1 should remain")
	}
	if _, ok := svc.ByID(sess2.ID); !ok {
		t.Errorf("sess2 should remain")
	}

	// 4. DELETE /api/sessions/{id}?scope=all on sess1
	reqDelAll := httptest.NewRequest(http.MethodDelete, "/api/sessions/"+sess1.ID+"?scope=all", nil)
	recDelAll := httptest.NewRecorder()
	handler.ServeHTTP(recDelAll, reqDelAll)
	if recDelAll.Code != http.StatusOK {
		t.Fatalf("DELETE /api/sessions/%s?scope=all: got %d (%s)", sess1.ID, recDelAll.Code, recDelAll.Body.String())
	}
	if svc.Count() != 2 { // initial test server had 2 sessions seeded
		// Check that neither sess1 nor sess2 exist
		if _, ok := svc.ByID(sess1.ID); ok {
			t.Errorf("sess1 should be deleted")
		}
		if _, ok := svc.ByID(sess2.ID); ok {
			t.Errorf("sess2 should be deleted")
		}
	}
}

func TestCalendarSettingsAPI(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. GET /api/calendars/settings
	reqGet := httptest.NewRequest(http.MethodGet, "/api/calendars/settings", nil)
	recGet := httptest.NewRecorder()
	handler.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET /api/calendars/settings: %d", recGet.Code)
	}

	// 2. POST /api/calendars/settings with visible_fields and duration
	vf := "Дата; Наименование; Заметка"
	dur := 45
	theme := "nord"
	body, _ := json.Marshal(map[string]interface{}{
		"visible_fields":   vf,
		"default_duration": dur,
		"theme":            theme,
	})
	reqPost := httptest.NewRequest(http.MethodPost, "/api/calendars/settings", bytes.NewReader(body))
	recPost := httptest.NewRecorder()
	handler.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusOK {
		t.Fatalf("POST /api/calendars/settings: %d (%s)", recPost.Code, recPost.Body.String())
	}

	st := svc.Settings()
	if st == nil || st.VisibleFields == nil || *st.VisibleFields != vf {
		t.Fatalf("expected visible_fields %q, got %+v", vf, st)
	}
	if st.DefaultDuration == nil || *st.DefaultDuration != 45 {
		t.Fatalf("expected default_duration 45, got %+v", st)
	}
	if st.Theme == nil || *st.Theme != "nord" {
		t.Fatalf("expected theme nord, got %+v", st)
	}

	// 3. Reset settings
	bodyReset, _ := json.Marshal(map[string]interface{}{"reset": true})
	reqReset := httptest.NewRequest(http.MethodPost, "/api/calendars/settings", bytes.NewReader(bodyReset))
	recReset := httptest.NewRecorder()
	handler.ServeHTTP(recReset, reqReset)
	if recReset.Code != http.StatusOK {
		t.Fatalf("POST /api/calendars/settings reset: %d", recReset.Code)
	}

	if svc.Settings() != nil {
		t.Fatalf("expected nil settings after reset, got %+v", svc.Settings())
	}
}

func TestLocaleAPI(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/locale", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/locale failed: status %d", rec.Code)
	}

	var res struct {
		OK        bool              `json:"ok"`
		Lang      string            `json:"lang"`
		Available []map[string]any  `json:"available"`
		Strings   map[string]string `json:"strings"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !res.OK {
		t.Errorf("expected ok=true")
	}
	if res.Lang == "" {
		t.Errorf("expected non-empty lang")
	}
	if len(res.Available) < 2 {
		t.Errorf("expected at least 2 available languages, got %d", len(res.Available))
	}
	if len(res.Strings) == 0 {
		t.Errorf("expected non-empty strings map")
	}
	if res.Strings["menu.add"] == "" {
		t.Errorf("expected 'menu.add' in strings map")
	}
}

func TestLocaleTemplateAPI(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/locale/template?base=en&code=de&name=Deutsch", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/locale/template failed: status %d", rec.Code)
	}

	var res map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode template JSON: %v", err)
	}
	meta, ok := res["_meta"].(map[string]any)
	if !ok || meta["code"] != "de" {
		t.Errorf("expected template code 'de', got %v", meta["code"])
	}
}

func TestFilterProfilesAPI(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Initial GET - empty or default
	req := httptest.NewRequest(http.MethodGet, "/api/filter-profiles", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/filter-profiles failed: status %d", rec.Code)
	}

	// 2. POST create a profile
	profile := models.FilterProfile{
		Name:          "Work Tasks",
		Types:         []string{"Работа", "Проект"},
		StatsTypes:    []string{"Работа"},
		Statuses:      []string{"активна"},
		CashMode:      "positive",
		MinCash:       "100",
		MaxCash:       "500",
		Period:        "month",
		OnlyUncounted: false,
	}
	body, _ := json.Marshal(profile)
	req = httptest.NewRequest(http.MethodPost, "/api/filter-profiles", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/filter-profiles failed: status %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. GET check saved profile
	req = httptest.NewRequest(http.MethodGet, "/api/filter-profiles", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var getRes struct {
		Profiles map[string]models.FilterProfile `json:"profiles"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&getRes); err != nil {
		t.Fatalf("decode GET /api/filter-profiles failed: %v", err)
	}
	p, ok := getRes.Profiles["Work Tasks"]
	if !ok {
		t.Fatalf("expected profile 'Work Tasks' in profiles")
	}
	if len(p.Types) != 2 || p.CashMode != "positive" || p.MinCash != "100" {
		t.Errorf("unexpected profile contents: %+v", p)
	}

	// 4. DELETE the profile
	req = httptest.NewRequest(http.MethodDelete, "/api/filter-profiles/Work%20Tasks", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/filter-profiles failed: status %d (%s)", rec.Code, rec.Body.String())
	}

	// 5. GET check deleted
	req = httptest.NewRequest(http.MethodGet, "/api/filter-profiles", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var getRes2 struct {
		Profiles map[string]models.FilterProfile `json:"profiles"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&getRes2)
	if _, exists := getRes2.Profiles["Work Tasks"]; exists {
		t.Errorf("expected 'Work Tasks' to be deleted")
	}
}

func TestLastFilterAPI(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Initial GET /api/last-filter should have null filter
	req := httptest.NewRequest(http.MethodGet, "/api/last-filter", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/last-filter failed: status %d", rec.Code)
	}
	var res1 struct {
		LastFilter *models.FilterProfile `json:"last_filter"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res1); err != nil {
		t.Fatalf("decode res1 failed: %v", err)
	}
	if res1.LastFilter != nil {
		t.Fatalf("expected initial last_filter to be nil, got: %+v", res1.LastFilter)
	}

	// 2. POST /api/last-filter to save active filters
	profile := models.FilterProfile{
		Types:         []string{"Работа"},
		StatsTypes:    []string{"Работа"},
		Statuses:      []string{"активна"},
		StatsStatuses: []string{"активна"},
		CashMode:      "positive",
		Series:        "all",
		Period:        "week",
		OnlyUncounted: false,
	}
	postData, _ := json.Marshal(map[string]interface{}{
		"last_filter": profile,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/last-filter", bytes.NewReader(postData))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/last-filter failed: status %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. GET /api/last-filter returns saved profile
	req = httptest.NewRequest(http.MethodGet, "/api/last-filter", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var res2 struct {
		LastFilter *models.FilterProfile `json:"last_filter"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res2); err != nil {
		t.Fatalf("decode res2 failed: %v", err)
	}
	if res2.LastFilter == nil {
		t.Fatalf("expected last_filter to be present")
	}
	if len(res2.LastFilter.Types) != 1 || res2.LastFilter.Types[0] != "Работа" || res2.LastFilter.Period != "week" {
		t.Fatalf("unexpected last_filter: %+v", res2.LastFilter)
	}

	// 4. GET /api/config also includes config.last_filter
	req = httptest.NewRequest(http.MethodGet, "/api/config", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var cfgRes struct {
		Config struct {
			LastFilter *models.FilterProfile `json:"last_filter"`
		} `json:"config"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&cfgRes); err != nil {
		t.Fatalf("decode cfgRes failed: %v", err)
	}
	if cfgRes.Config.LastFilter == nil || cfgRes.Config.LastFilter.Period != "week" {
		t.Fatalf("expected config.last_filter to have period=week, got: %+v", cfgRes.Config.LastFilter)
	}

	// 5. DELETE /api/last-filter clears filter
	req = httptest.NewRequest(http.MethodDelete, "/api/last-filter", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/last-filter failed: status %d", rec.Code)
	}

	// 6. Verify GET /api/last-filter is nil
	req = httptest.NewRequest(http.MethodGet, "/api/last-filter", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var res3 struct {
		LastFilter *models.FilterProfile `json:"last_filter"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&res3)
	if res3.LastFilter != nil {
		t.Fatalf("expected last_filter to be nil after DELETE, got: %+v", res3.LastFilter)
	}

	// 7. POST with clear: true
	postData2, _ := json.Marshal(map[string]interface{}{
		"last_filter": profile,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/last-filter", bytes.NewReader(postData2))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	clearData, _ := json.Marshal(map[string]interface{}{
		"clear": true,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/last-filter", bytes.NewReader(clearData))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var res4 struct {
		LastFilter *models.FilterProfile `json:"last_filter"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&res4)
	if res4.LastFilter != nil {
		t.Fatalf("expected last_filter to be nil after clear:true, got: %+v", res4.LastFilter)
	}
}

func TestSecurityCORSAndLoopbackRestrictions(t *testing.T) {
	srv, _, _ := newTestServer(t)
	handler := srv.Routes()

	// 1. Cross-origin POST from evil.com must be rejected with 403
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(`{"date":"2026-12-03","time":"10:00","name":"Evil"}`))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin POST, got %d", rec.Code)
	}

	// 2. Cross-origin GET must NOT return Access-Control-Allow-Origin: *
	req = httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if acao := rec.Header().Get("Access-Control-Allow-Origin"); acao != "" {
		t.Fatalf("expected empty Access-Control-Allow-Origin for cross-origin GET, got %q", acao)
	}

	// 3. Same-origin / localhost alias on same port is allowed
	req = httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Origin", "http://localhost:8080")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8080" {
		t.Fatalf("expected 200 with matching ACAO for localhost alias, got code=%d acao=%q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}

	// 4. Non-loopback POST /api/service/action must be blocked with 403
	req = httptest.NewRequest(http.MethodPost, "/api/service/action", bytes.NewBufferString(`{"action":"restart"}`))
	req.RemoteAddr = "192.168.1.50:54321"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for remote /api/service/action, got %d", rec.Code)
	}

	// 5. Non-loopback data_path change must be blocked with 403
	req = httptest.NewRequest(http.MethodPut, "/api/config", bytes.NewBufferString(fmt.Sprintf(`{"data_path": %q}`, t.TempDir())))
	req.RemoteAddr = "192.168.1.50:54321"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for remote data_path change, got %d", rec.Code)
	}
}

func TestSecurityColorValidationLocaleAndInMemoryExport(t *testing.T) {
	srv, _, dir := newTestServer(t)
	handler := srv.Routes()

	// 1. Reject XSS payload in color on session create
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(`{"date":"2026-12-03","time":"10:00","name":"=CMD|' /C calc'!A0","color":"<img src=x onerror=alert(1)>"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid color payload, got %d", rec.Code)
	}

	// 2. Accept valid 3-digit/6-digit HEX and create session with formula-like name
	req = httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(`{"date":"2026-12-03","time":"10:00","name":"=SUM(A1:A2)","color":"#f0A"}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid hex color, got %d: %s", rec.Code, rec.Body.String())
	}
	var createRes struct {
		FirstID string `json:"first_id"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&createRes)
	created, ok := srv.svc.ByID(createRes.FirstID)
	if !ok || created.Color != "#ff00aa" {
		t.Fatalf("expected normalized color #ff00aa, got ok=%v color=%q", ok, created.Color)
	}

	// 3. Download CSV in memory: must not create orphaned export_*.csv files & must neutralize formula
	req = httptest.NewRequest(http.MethodGet, "/api/export?download=true", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for CSV download, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "'=SUM(A1:A2)") {
		t.Fatalf("expected formula cell neutralized with leading apostrophe, got:\n%s", rec.Body.String())
	}
	csvFiles, _ := filepath.Glob(filepath.Join(dir, "export_*.csv"))
	if len(csvFiles) != 0 {
		t.Fatalf("expected no orphaned export_*.csv files on download=true, found %v", csvFiles)
	}

	// 4. Sanitize locale template filename
	req = httptest.NewRequest(http.MethodGet, "/api/locale/template?code=../evil%22%3Bx", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for locale template, got %d", rec.Code)
	}
	cd := rec.Header().Get("Content-Disposition")
	if cd != `attachment; filename="mycal_locale--evilx.json"` {
		t.Fatalf("unexpected sanitized Content-Disposition: %q", cd)
	}
}

func TestRepairDataDoctorEndpoint(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	handler := srv.Routes()

	// Inject a session with negative duration
	_ = svc.Add(models.Session{
		ID:       "20261203150000",
		Time:     "15:00",
		Name:     "Битая запись",
		Duration: -30,
	})

	// 1. GET /api/repair should report at least 1 issue
	req := httptest.NewRequest(http.MethodGet, "/api/repair", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/repair: got %d", rec.Code)
	}
	var diag struct {
		Count int `json:"count"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&diag)
	if diag.Count == 0 {
		t.Fatalf("expected Data Doctor to detect negative duration issue")
	}

	// 2. POST /api/repair should fix it
	req = httptest.NewRequest(http.MethodPost, "/api/repair", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/repair: got %d: %s", rec.Code, rec.Body.String())
	}
	var rep struct {
		Fixed     int `json:"fixed"`
		Remaining int `json:"remaining"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&rep)
	if rep.Fixed == 0 || rep.Remaining != 0 {
		t.Fatalf("expected fixed>0 and remaining=0, got %+v", rep)
	}
}
