package app

import (
	"bufio"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"mycalendar/calendar"
	"mycalendar/config"
	"mycalendar/models"
)

func TestExtractStatusArg(t *testing.T) {
	stVal, rem := extractStatusArg([]string{"--status", "Выполнено", "15-20"})
	if stVal != "Выполнено" || len(rem) != 1 || rem[0] != "15-20" {
		t.Errorf("extractStatusArg: got %q, %v", stVal, rem)
	}

	stVal, rem = extractStatusArg([]string{"-s=В архиве", "2026"})
	if stVal != "В архиве" || len(rem) != 1 || rem[0] != "2026" {
		t.Errorf("extractStatusArg: got %q, %v", stVal, rem)
	}

	stVal, rem = extractStatusArg([]string{"--статус", "Отложено"})
	if stVal != "Отложено" || len(rem) != 0 {
		t.Errorf("extractStatusArg: got %q, %v", stVal, rem)
	}

	stVal, rem = extractStatusArg([]string{"15-20"})
	if stVal != "" || len(rem) != 1 || rem[0] != "15-20" {
		t.Errorf("extractStatusArg: got %q, %v", stVal, rem)
	}
}

func TestCalendarStatuses_Dynamic(t *testing.T) {
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatal(err)
	}

	_ = svc.Add(models.Session{ID: "20261101100000", Name: "С1", Type: "Спорт", Status: "В процессе", Duration: 30})
	_ = svc.Add(models.Session{ID: "20261102110000", Name: "С2", Type: "Работа", Status: "", Duration: 45})
	_ = svc.Save(context.Background())

	cfg := config.DefaultConfig()
	cfg.CustomStatuses = []string{"Кастомный"}

	a := &App{
		svc:     svc,
		cfg:     cfg,
		cfgPath: filepath.Join(dir, config.ConfigFile),
		ctx:     context.Background(),
	}

	statuses := a.calendarStatuses(true)
	// Check that custom status is included
	foundCustom := false
	foundInProcess := false
	foundEmpty := false
	for _, s := range statuses {
		if s == "Кастомный" {
			foundCustom = true
		}
		if s == "В процессе" {
			foundInProcess = true
		}
		if s == calendar.EmptyStatusAltLabel {
			foundEmpty = true
		}
	}

	if !foundCustom {
		t.Errorf("expected 'Кастомный' in statuses: %v", statuses)
	}
	if !foundInProcess {
		t.Errorf("expected 'В процессе' in statuses: %v", statuses)
	}
	if !foundEmpty {
		t.Errorf("expected empty status label in statuses: %v", statuses)
	}
}

func TestFilterCLI_WithArgs(t *testing.T) {
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatal(err)
	}

	_ = svc.Add(models.Session{ID: "20261101100000", Name: "Тренировка", Type: "Спорт", Status: "Выполнено", Cash: 1000})
	_ = svc.Add(models.Session{ID: "20261102110000", Name: "Созвон", Type: "Работа", Status: "В процессе", Cash: 0})
	_ = svc.Save(context.Background())

	// Test RunCLI with filter command and Enter (to exit detail loop)
	script := lines("")
	cfg := config.DefaultConfig()
	a := &App{
		svc:     svc,
		cfg:     cfg,
		cfgPath: filepath.Join(dir, config.ConfigFile),
		ctx:     context.Background(),
		in:      bufio.NewReader(strings.NewReader(script)),
	}

	ok := a.RunCLI("filter", []string{"type:Спорт", "status:Выполнено", "cash:>0"})
	if !ok {
		t.Errorf("RunCLI filter returned false")
	}

	// Also test Russian query
	scriptRu := lines("")
	aRu := &App{
		svc:     svc,
		cfg:     cfg,
		cfgPath: filepath.Join(dir, config.ConfigFile),
		ctx:     context.Background(),
		in:      bufio.NewReader(strings.NewReader(scriptRu)),
	}
	okRu := aRu.RunCLI("фильтр", []string{"тип:Спорт", "статус:Выполнено", "кэш:да"})
	if !okRu {
		t.Errorf("RunCLI фильтр returned false")
	}
}

func TestFilterMenuInteractive_Flow(t *testing.T) {
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatal(err)
	}

	_ = svc.Add(models.Session{ID: "20261101100000", Name: "СпортСессия", Type: "Спорт", Status: "Выполнено", Cash: 1000})
	_ = svc.Add(models.Session{ID: "20261102110000", Name: "РаботаСессия", Type: "Работа", Status: "В ожидании", Cash: 0})
	_ = svc.Save(context.Background())

	// Interactive filter script:
	// 1. "2" (Типы) -> pickTypes: "спорт", "1", "" (confirm)
	// 2. "7" (Показать результат)
	// 3. detailLoop: "" (Enter to exit back)
	// 4. "0" (Назад из меню фильтра)
	script := lines("2", "спорт", "1", "", "7", "", "0")
	cfg := config.DefaultConfig()
	a := &App{
		svc:     svc,
		cfg:     cfg,
		cfgPath: filepath.Join(dir, config.ConfigFile),
		ctx:     context.Background(),
		in:      bufio.NewReader(strings.NewReader(script)),
	}

	shown := a.filterMenuInteractive(a.svc.All(), "Все записи")
	if !shown {
		t.Errorf("expected filterMenuInteractive to return true after showing result")
	}
}

func TestParityCLIFilterProfilesAndShortcuts(t *testing.T) {
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.Add(models.Session{ID: "20261101100000", Time: "10:00", Name: "Бета", Type: "Спорт", Status: "Выполнено", Duration: 90, Cash: 500})
	_ = svc.Add(models.Session{ID: "20261102110000", Time: "11:00", Name: "Альфа", Type: "Работа", Status: "Активно", Duration: 30, Cash: 0})
	_ = svc.Save(context.Background())

	cfg := config.DefaultConfig()
	cfg.FilterProfiles = map[string]models.FilterProfile{
		"СпортДолго": {
			Name:   "СпортДолго",
			Types:  []string{"Спорт"},
			MinDur: 60,
		},
	}

	// 1. RunCLI filter @СпортДолго + toggle NoStats with "#1" + Enter to exit
	a := &App{
		svc:     svc,
		cfg:     cfg,
		cfgPath: filepath.Join(dir, config.ConfigFile),
		ctx:     context.Background(),
		in:      bufio.NewReader(strings.NewReader(lines("#1", ""))),
	}
	if !a.RunCLI("filter", []string{"@СпортДолго"}) {
		t.Fatalf("RunCLI filter @profile failed")
	}
	s, ok := svc.ByID("20261101100000")
	if !ok || !s.NoStats {
		t.Fatalf("expected #1 shortcut in detailLoop to toggle NoStats=true, got %+v", s)
	}
}
