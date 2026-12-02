package calendar

import (
	"testing"

	"mycalendar/models"
)

func TestFilterCriteria_Match(t *testing.T) {
	s1 := models.Session{
		ID:       "2026110501",
		Time:     "10:00",
		Name:     "Рабочий созвон",
		Type:     "Работа",
		Duration: 60,
		Notes:    "Обсудить проект",
		Status:   "Завершено",
		SeriesID: "series-123",
		Cash:     1500.0,
	}
	s2 := models.Session{
		ID:       "2026110802",
		Time:     "14:30",
		Name:     "Тренировка в зале",
		Type:     "Спорт",
		Duration: 90,
		Notes:    "Кардио",
		Status:   "Активно",
		SeriesID: "",
		Cash:     0.0,
	}
	s3 := models.Session{
		ID:       "2026111003",
		Time:     "19:00",
		Name:     "Без типа и статуса",
		Type:     "",
		Duration: 25,
		Notes:    "",
		Status:   "",
		SeriesID: "",
		Cash:     200.0,
	}

	sessions := []models.Session{s1, s2, s3}

	// 1. Empty criteria matches everything
	fcEmpty := FilterCriteria{}
	if len(FilterSessions(sessions, fcEmpty)) != 3 {
		t.Fatalf("expected 3 sessions for empty filter, got %d", len(FilterSessions(sessions, fcEmpty)))
	}

	// 2. Filter by Type
	fcType := FilterCriteria{Types: []string{"работа"}}
	resType := FilterSessions(sessions, fcType)
	if len(resType) != 1 || resType[0].ID != "2026110501" {
		t.Fatalf("expected s1 for type 'работа', got %+v", resType)
	}

	// 3. Filter by EmptyTypeLabel
	fcEmptyType := FilterCriteria{Types: []string{EmptyTypeLabel}}
	resEmptyType := FilterSessions(sessions, fcEmptyType)
	if len(resEmptyType) != 1 || resEmptyType[0].ID != "2026111003" {
		t.Fatalf("expected s3 for empty type, got %+v", resEmptyType)
	}

	// 4. Filter by Status
	fcStatus := FilterCriteria{Statuses: []string{"Активно"}}
	resStatus := FilterSessions(sessions, fcStatus)
	if len(resStatus) != 1 || resStatus[0].ID != "2026110802" {
		t.Fatalf("expected s2 for status 'Активно', got %+v", resStatus)
	}

	// 5. Filter by EmptyStatusLabel
	fcEmptyStatus := FilterCriteria{Statuses: []string{EmptyStatusLabel}}
	resEmptyStatus := FilterSessions(sessions, fcEmptyStatus)
	if len(resEmptyStatus) != 1 || resEmptyStatus[0].ID != "2026111003" {
		t.Fatalf("expected s3 for empty status, got %+v", resEmptyStatus)
	}

	// 6. Filter by Date range
	fcDate := FilterCriteria{DateFrom: "2026-11-06", DateTo: "2026-11-09"}
	resDate := FilterSessions(sessions, fcDate)
	if len(resDate) != 1 || resDate[0].ID != "2026110802" {
		t.Fatalf("expected s2 for date range, got %+v", resDate)
	}

	// 7. Filter by Cash
	hasCashTrue := true
	fcCash := FilterCriteria{HasCash: &hasCashTrue}
	resCash := FilterSessions(sessions, fcCash)
	if len(resCash) != 2 {
		t.Fatalf("expected 2 sessions with cash != 0, got %d", len(resCash))
	}

	// Test negative cash sessions
	sNeg := models.Session{ID: "2026111104", Time: "12:00", Name: "Расход", Cash: -500.0}
	sessionsWithNeg := append(sessions, sNeg)

	resHasAnyCash := FilterSessions(sessionsWithNeg, FilterCriteria{CashMode: CashModeHasCash})
	if len(resHasAnyCash) != 3 { // s1 (1500), s3 (200), sNeg (-500)
		t.Fatalf("expected 3 sessions with any cash != 0, got %d", len(resHasAnyCash))
	}

	resIncome := FilterSessions(sessionsWithNeg, FilterCriteria{CashMode: CashModePositive})
	if len(resIncome) != 2 { // s1 (1500), s3 (200)
		t.Fatalf("expected 2 income sessions > 0, got %d", len(resIncome))
	}

	resExpense := FilterSessions(sessionsWithNeg, FilterCriteria{CashMode: CashModeNegative})
	if len(resExpense) != 1 || resExpense[0].ID != "2026111104" {
		t.Fatalf("expected 1 expense session < 0, got %+v", resExpense)
	}

	resNoCash := FilterSessions(sessionsWithNeg, FilterCriteria{CashMode: CashModeNoCash})
	if len(resNoCash) != 1 || resNoCash[0].ID != "2026110802" {
		t.Fatalf("expected 1 session with 0 cash, got %+v", resNoCash)
	}

	minCash := 1000.0
	fcMinCash := FilterCriteria{MinCash: &minCash}
	resMinCash := FilterSessions(sessions, fcMinCash)
	if len(resMinCash) != 1 || resMinCash[0].ID != "2026110501" {
		t.Fatalf("expected s1 for min cash 1000, got %+v", resMinCash)
	}

	// 8. Test NoStats and StatsTypes/StatsStatuses
	sNoStats := models.Session{ID: "2026111205", Time: "15:00", Name: "Исключённая", Type: "Спорт", Duration: 60, Cash: 300, NoStats: true}
	allTestSessions := append(sessions, sNoStats)

	// Normal stats computation: sNoStats is excluded
	st := ComputeStats(allTestSessions)
	if st.ExcludedCount != 1 {
		t.Fatalf("expected 1 excluded session, got %d", st.ExcludedCount)
	}
	if st.Count != 3 {
		t.Fatalf("expected 3 counted sessions, got %d", st.Count)
	}

	// Filter with OnlyUncounted=true
	resUncounted := FilterSessions(allTestSessions, FilterCriteria{OnlyUncounted: true})
	if len(resUncounted) != 1 || resUncounted[0].ID != "2026111205" {
		t.Fatalf("expected sNoStats in OnlyUncounted filter, got %+v", resUncounted)
	}

	// Filter stats by StatsTypes: only "Работа" counted in stats
	stTypes := ComputeStatsWithFilter(allTestSessions, []string{"Работа"}, nil)
	// In allTestSessions: s1 is "Спорт" (uncounted by type), s2 is "Работа" (counted), s3 is "Спорт" (uncounted by type), sNoStats (uncounted by NoStats)
	if stTypes.Count != 1 || stTypes.ExcludedCount != 3 {
		t.Fatalf("expected 1 counted and 3 excluded with StatsTypes=Работа, got count=%d, excluded=%d", stTypes.Count, stTypes.ExcludedCount)
	}

	// 8. Filter by Duration
	fcDur := FilterCriteria{MinDuration: 30, MaxDuration: 70}
	resDur := FilterSessions(sessions, fcDur)
	if len(resDur) != 1 || resDur[0].ID != "2026110501" {
		t.Fatalf("expected s1 for duration 30..70, got %+v", resDur)
	}

	// 9. Filter by Series
	fcSeries := FilterCriteria{SeriesMode: SeriesModeSeries}
	resSeries := FilterSessions(sessions, fcSeries)
	if len(resSeries) != 1 || resSeries[0].ID != "2026110501" {
		t.Fatalf("expected s1 for series only, got %+v", resSeries)
	}

	fcSingle := FilterCriteria{SeriesMode: SeriesModeSingle}
	resSingle := FilterSessions(sessions, fcSingle)
	if len(resSingle) != 2 {
		t.Fatalf("expected 2 single sessions, got %d", len(resSingle))
	}

	// 10. Filter by Query text
	fcQuery := FilterCriteria{Query: "созвон"}
	resQuery := FilterSessions(sessions, fcQuery)
	if len(resQuery) != 1 || resQuery[0].ID != "2026110501" {
		t.Fatalf("expected s1 for query 'созвон', got %+v", resQuery)
	}
}

func TestParseFilterQuery(t *testing.T) {
	input := "type:работа,спорт status:активно cash:>500 dur:>=60 series:yes созвон"
	fc := ParseFilterQuery(input)

	if len(fc.Types) != 2 || fc.Types[0] != "работа" || fc.Types[1] != "спорт" {
		t.Errorf("unexpected types: %+v", fc.Types)
	}
	if len(fc.Statuses) != 1 || fc.Statuses[0] != "активно" {
		t.Errorf("unexpected statuses: %+v", fc.Statuses)
	}
	if fc.MinCash == nil || *fc.MinCash <= 500 {
		t.Errorf("expected min cash > 500, got %+v", fc.MinCash)
	}
	if fc.MinDuration != 60 {
		t.Errorf("expected min duration 60, got %d", fc.MinDuration)
	}
	if fc.SeriesMode != SeriesModeSeries {
		t.Errorf("expected series mode series, got %q", fc.SeriesMode)
	}
	if fc.Query != "созвон" {
		t.Errorf("expected query 'созвон', got %q", fc.Query)
	}
	if fc.ActiveCount() != 6 {
		t.Errorf("expected active count 6, got %d", fc.ActiveCount())
	}
	if fc.Summary() == "" {
		t.Errorf("expected non-empty summary")
	}

	// Test Russian keys, quotes and dash syntax
	inputRu := `--тип="Спорт и отдых" --статус="В архиве" кэш:да серия:серии мин_кэш:1000`
	fcRu := ParseFilterQuery(inputRu)
	if len(fcRu.Types) != 1 || fcRu.Types[0] != "Спорт и отдых" {
		t.Errorf("expected type 'Спорт и отдых', got %+v", fcRu.Types)
	}
	if len(fcRu.Statuses) != 1 || fcRu.Statuses[0] != "В архиве" {
		t.Errorf("expected status 'В архиве', got %+v", fcRu.Statuses)
	}
	if fcRu.HasCash == nil || !*fcRu.HasCash {
		t.Errorf("expected HasCash=true")
	}
	if fcRu.SeriesMode != SeriesModeSeries {
		t.Errorf("expected SeriesModeSeries, got %q", fcRu.SeriesMode)
	}
	if fcRu.MinCash == nil || *fcRu.MinCash != 1000 {
		t.Errorf("expected MinCash 1000, got %+v", fcRu.MinCash)
	}
}
