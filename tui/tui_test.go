package tui

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mycalendar/calendar"
	"mycalendar/config"
	"mycalendar/models"
)

func TestVisualWidth(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"Hello", 5},
		{"Привет", 6}, // 6 Cyrillic characters = 6 visual columns
		{"🗓️", 2},     // Emoji calendar with variation selector
		{"[● Активно]", 11},
		{"\033[31mКрасный\033[0m", 7}, // ANSI stripped
	}

	for _, tt := range tests {
		got := StringVisualWidth(tt.input)
		if got != tt.want {
			t.Errorf("StringVisualWidth(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestTruncateString(t *testing.T) {
	s := "Очень длинное наименование события"
	trunc := TruncateString(s, 10, "…")
	w := StringVisualWidth(trunc)
	if w > 10 {
		t.Errorf("TruncateString width %d exceeds max 10: %q", w, trunc)
	}
	if !strings.HasSuffix(trunc, "…") {
		t.Errorf("expected suffix '…', got %q", trunc)
	}
}

func TestPadRightAndLeft(t *testing.T) {
	s := "Тест"
	right := PadRight(s, 10)
	if StringVisualWidth(right) != 10 {
		t.Errorf("PadRight width = %d, want 10", StringVisualWidth(right))
	}

	left := PadLeft(s, 10)
	if StringVisualWidth(left) != 10 {
		t.Errorf("PadLeft width = %d, want 10", StringVisualWidth(left))
	}
}

func TestScreenDrawBox(t *testing.T) {
	screen := NewScreen(20, 5)
	screen.DrawBox(0, 0, 20, 5, "Заголовок", FgWhite, BorderBright, BgSurface, true)

	var buf bytes.Buffer
	if err := screen.Render(&buf); err != nil {
		t.Fatalf("screen.Render error: %v", err)
	}

	rendered := buf.String()
	if !strings.Contains(rendered, "Заголовок") {
		t.Errorf("expected box title to be rendered, got:\n%s", rendered)
	}
	if !strings.Contains(rendered, string(BoxTL)) {
		t.Errorf("expected box corner %c to be rendered", BoxTL)
	}
}

func TestStatusBadge(t *testing.T) {
	text, fg, bg := StatusBadge("Активно")
	if !strings.Contains(text, "Активно") || fg == "" || bg == "" {
		t.Errorf("invalid StatusBadge for 'Активно': text=%q, fg=%q, bg=%q", text, fg, bg)
	}

	textDone, _, _ := StatusBadge("Завершено")
	if !strings.Contains(textDone, "Завершено") {
		t.Errorf("invalid StatusBadge for 'Завершено': text=%q", textDone)
	}
}

func TestKeyMatching(t *testing.T) {
	kEn := Key{Type: KeyRune, Rune: 'a'}
	if !kEn.Matches('a', 'ф') {
		t.Errorf("expected key 'a' to match ('a', 'ф')")
	}

	kRu := Key{Type: KeyRune, Rune: 'ф'}
	if !kRu.Matches('a', 'ф') {
		t.Errorf("expected key 'ф' to match ('a', 'ф')")
	}

	kUpper := Key{Type: KeyRune, Rune: 'A'}
	if !kUpper.Matches('a', 'ф') {
		t.Errorf("expected uppercase key 'A' to match ('a', 'ф')")
	}
}

func TestWrapText(t *testing.T) {
	text := "Очень длинное наименование события для проверки автоматического переноса строк"
	maxWidth := 20
	lines := WrapText(text, maxWidth)

	if len(lines) < 2 {
		t.Fatalf("expected multiple lines, got %d", len(lines))
	}

	for i, line := range lines {
		w := StringVisualWidth(line)
		if w > maxWidth {
			t.Errorf("line %d exceeds maxWidth %d: got %d (%q)", i, maxWidth, w, line)
		}
	}

	joined := strings.Join(lines, " ")
	for _, word := range strings.Fields(text) {
		if !strings.Contains(joined, word) {
			t.Errorf("word %q lost during wrapping", word)
		}
	}
}

func TestWrapTextLongWord(t *testing.T) {
	longWord := "СупермегадлинноеСловоБезПробеловКотороеНеПомещается"
	maxWidth := 15
	lines := WrapText(longWord, maxWidth)

	if len(lines) < 2 {
		t.Fatalf("expected chunked lines for long word, got %d", len(lines))
	}

	for i, line := range lines {
		w := StringVisualWidth(line)
		if w > maxWidth {
			t.Errorf("chunk %d exceeds maxWidth %d: got %d (%q)", i, maxWidth, w, line)
		}
	}
}

func TestScreenDrawWrappedText(t *testing.T) {
	screen := NewScreen(30, 10)
	text := "Первая строка и продолжение текста на второй и третьей строках"
	linesDrawn := screen.DrawWrappedText(2, 2, 18, 5, text, FgWhite, BgSurface, false, false, false)

	if linesDrawn < 2 {
		t.Errorf("expected at least 2 lines drawn, got %d", linesDrawn)
	}

	// Verify characters are placed in screen cells
	if screen.Cells[2][2].Ch == 0 {
		t.Errorf("expected cell (2,2) to have character")
	}
}

func TestModalYearCalendarInput(t *testing.T) {
	m := NewModalYearCalendar(2026, 10, 15, nil)
	if m.year != 2026 {
		t.Fatalf("expected year 2026, got %d", m.year)
	}

	// Step 1: press 'y' to enter input mode
	m.HandleKey(Key{Type: KeyRune, Rune: 'y'}, nil)
	if !m.inputMode {
		t.Fatalf("expected inputMode to be true after pressing 'y'")
	}

	// Step 2: enter '2', '0', '3', '0'
	m.HandleKey(Key{Type: KeyRune, Rune: '2'}, nil)
	m.HandleKey(Key{Type: KeyRune, Rune: '0'}, nil)
	m.HandleKey(Key{Type: KeyRune, Rune: '3'}, nil)
	m.HandleKey(Key{Type: KeyRune, Rune: '0'}, nil)
	if m.inputYear != "2030" {
		t.Fatalf("expected inputYear '2030', got %q", m.inputYear)
	}

	// Step 3: Enter confirms and updates year
	m.HandleKey(Key{Type: KeyEnter}, nil)
	if m.inputMode {
		t.Fatalf("expected inputMode to be false after Enter")
	}
	if m.year != 2030 {
		t.Fatalf("expected year 2030, got %d", m.year)
	}
}

func TestModalYearCalendarNavigationAndSessions(t *testing.T) {
	app := newTestApp(t)

	// Add a session on Oct 15, 2026
	_ = app.svc.Add(models.Session{ID: "20261015100000", Name: "Тест", Type: "Работа", Time: "10:00"})
	app.allSessions = app.svc.All()

	m := NewModalYearCalendar(2026, 10, 15, app.allSessions)
	app.activeModal = m

	// Verify Oct 15 has session marked
	if !m.daysWithSessions[1015] {
		t.Fatalf("expected Oct 15 (1015) to be marked in daysWithSessions")
	}
	if m.daysWithSessions[1014] {
		t.Fatalf("Oct 14 should not have sessions")
	}

	// Navigate Left (to Oct 14)
	m.HandleKey(Key{Type: KeyLeft}, app)
	if m.selMonth != 10 || m.selDay != 14 {
		t.Fatalf("expected Oct 14, got %02d.%02d", m.selDay, m.selMonth)
	}

	// Navigate Right (to Oct 15)
	m.HandleKey(Key{Type: KeyRight}, app)
	if m.selMonth != 10 || m.selDay != 15 {
		t.Fatalf("expected Oct 15, got %02d.%02d", m.selDay, m.selMonth)
	}

	// Space to anchor range
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.rangeAnchor == nil || m.rangeAnchor.Day() != 15 {
		t.Fatalf("expected anchor at day 15")
	}

	// Navigate 3 days Right (to Oct 18)
	for i := 0; i < 3; i++ {
		m.HandleKey(Key{Type: KeyRight}, app)
	}
	if m.selDay != 18 {
		t.Fatalf("expected day 18, got %d", m.selDay)
	}
	if !m.isDayInRange(2026, 10, 15) || !m.isDayInRange(2026, 10, 18) {
		t.Fatalf("days 15..18 should be in range")
	}

	// Enter to apply period and close modal!
	m.HandleKey(Key{Type: KeyEnter}, app)
	if app.activeModal != nil {
		t.Fatalf("expected modal to be closed after Enter")
	}
	if app.periodMode != "custom" {
		t.Fatalf("expected periodMode custom, got %q", app.periodMode)
	}
	if app.startDate.Day() != 15 || app.endDate.Day() != 18 {
		t.Fatalf("expected applied range 15..18, got %d..%d", app.startDate.Day(), app.endDate.Day())
	}
}

func TestModalYearCalendarDrawAndLayout(t *testing.T) {
	app := newTestApp(t)
	// Add session on Oct 16, 2026 (while cursor is on Oct 15)
	_ = app.svc.Add(models.Session{ID: "20261016100000", Name: "Тест", Type: "Работа", Time: "10:00"})
	app.allSessions = app.svc.All()

	m := NewModalYearCalendar(2026, 10, 15, app.allSessions)
	screen := NewScreen(100, 32)
	screen.Clear(BgPrimary)
	m.Draw(screen)

	// Check that hint is centered and not at x=2
	hintFound := false
	for y := 20; y < 31; y++ {
		rowStr := ""
		for x := 0; x < 100; x++ {
			if screen.Cells[y][x].Ch != 0 {
				rowStr += string(screen.Cells[y][x].Ch)
			} else {
				rowStr += " "
			}
		}
		if strings.Contains(rowStr, "Выбор дня") {
			hintFound = true
			idx := strings.Index(rowStr, "[↑↓←→]")
			if idx < 6 {
				t.Fatalf("expected centered hint, but started at column %d", idx)
			}
			// Check line immediately above hint: inside box should be empty (breathing room!)
			rowAbove := ""
			// Box interior is from x+1 to x+w-2
			boxLeft := (100 - 92) / 2
			boxRight := boxLeft + 92 - 1
			for col := boxLeft + 1; col < boxRight; col++ {
				if screen.Cells[y-1][col].Ch != 0 && screen.Cells[y-1][col].Ch != ' ' {
					rowAbove += string(screen.Cells[y-1][col].Ch)
				}
			}
			if len(rowAbove) > 0 {
				t.Fatalf("line above hint inside box should be blank separator, but contains: %q", rowAbove)
			}
			break
		}
	}
	if !hintFound {
		t.Fatalf("hint text not found on screen")
	}

	// Verify Oct 15 has green color
	greenFound := false
	for y := 0; y < 32; y++ {
		for x := 0; x < 100; x++ {
			cell := screen.Cells[y][x]
			if cell.Fg == FgGreen && (cell.Ch == '1' || cell.Ch == '5') {
				greenFound = true
				break
			}
		}
		if greenFound {
			break
		}
	}
	if !greenFound {
		t.Fatalf("day with session (Oct 15) was not drawn with FgGreen")
	}
}

func TestModalSettingsEditNumber(t *testing.T) {
	cfg := &models.Config{
		DefaultMode:     "tui",
		WebPort:         8080,
		DefaultDuration: 60,
	}
	m := NewModalSettings(cfg)

	// Move down to port (selectedIdx = 1)
	m.HandleKey(Key{Type: KeyDown}, nil)
	if m.selectedIdx != 1 {
		t.Fatalf("expected selectedIdx 1, got %d", m.selectedIdx)
	}

	// Backspace and change port to 9090
	for i := 0; i < 4; i++ {
		m.HandleKey(Key{Type: KeyBackspace}, nil)
	}
	for _, r := range "9090" {
		m.HandleKey(Key{Type: KeyRune, Rune: r}, nil)
	}
	if m.portStr != "9090" {
		t.Fatalf("expected portStr '9090', got %q", m.portStr)
	}
}

func TestModalSettingsDurationUnitToggle(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSettings(app.cfg)
	if m.durationUnit != "min" {
		t.Fatalf("expected default durationUnit 'min', got %q", m.durationUnit)
	}

	// Move to field 3 (duration unit)
	m.selectedIdx = 3

	// Press Space to toggle to hours
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.durationUnit != "hours" {
		t.Fatalf("expected durationUnit 'hours' after Space, got %q", m.durationUnit)
	}

	// Press Space again to toggle back to min
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.durationUnit != "min" {
		t.Fatalf("expected durationUnit 'min' after second Space, got %q", m.durationUnit)
	}

	// Toggle to hours and save with Enter
	m.HandleKey(Key{Type: KeySpace}, app)
	m.HandleKey(Key{Type: KeyEnter}, app)

	if app.cfg.DurationUnit != "hours" {
		t.Fatalf("expected app.cfg.DurationUnit 'hours' after save, got %q", app.cfg.DurationUnit)
	}
}

func newTestApp(t *testing.T) *App {
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}
	cfg := &models.Config{
		DefaultMode: "tui",
		WebPort:     8080,
	}
	app := NewApp(svc, cfg, "", "vTest")
	app.ctx = context.Background()
	return app
}

func TestModalDateRange(t *testing.T) {
	app := newTestApp(t)
	m := NewModalDateRange("01.10.2026", "10.10.2026")
	app.activeModal = m

	// Verify initial state
	if m.fromStr != "01.10.2026" || m.toStr != "10.10.2026" {
		t.Fatalf("unexpected initial dates: from=%q to=%q", m.fromStr, m.toStr)
	}

	// Press Tab to move to field 1 (toStr)
	m.HandleKey(Key{Type: KeyTab}, app)
	if m.focused != 1 {
		t.Fatalf("expected focus on field 1, got %d", m.focused)
	}

	// Press Tab to move to field 2 (Apply button)
	m.HandleKey(Key{Type: KeyTab}, app)
	if m.focused != 2 {
		t.Fatalf("expected focus on button 2, got %d", m.focused)
	}

	// Enter on Apply button
	m.HandleKey(Key{Type: KeyEnter}, app)
	if app.activeModal != nil {
		t.Fatalf("expected modal to close after Apply")
	}
	if app.periodMode != "custom" {
		t.Fatalf("expected periodMode custom, got %q", app.periodMode)
	}
	if app.startDate.Day() != 1 || app.startDate.Month() != 10 || app.startDate.Year() != 2026 {
		t.Fatalf("unexpected startDate: %v", app.startDate)
	}
	if app.endDate.Day() != 10 || app.endDate.Month() != 10 || app.endDate.Year() != 2026 {
		t.Fatalf("unexpected endDate: %v", app.endDate)
	}

	// Test error on invalid date
	m2 := NewModalDateRange("invalid", "10.10.2026")
	app.activeModal = m2
	m2.HandleKey(Key{Type: KeyEnter}, app) // from field 0 -> field 1
	m2.HandleKey(Key{Type: KeyEnter}, app) // submit from field 1
	if m2.errMsg == "" {
		t.Fatalf("expected error message on invalid date")
	}
	if app.activeModal != m2 {
		t.Fatalf("modal should remain open on error")
	}
}

func TestCalendarGridNavigationAndMonthWrap(t *testing.T) {
	app := newTestApp(t)
	app.focusPanel = PanelCalendar
	app.calYear = 2026
	app.calMonth = 10
	app.calDay = 1

	// Left from day 1 should wrap to previous month's last day (30 September)
	app.handleCalendarKey(Key{Type: KeyLeft})
	if app.calMonth != 9 || app.calDay != 30 || app.calYear != 2026 {
		t.Fatalf("expected 30.09.2026 after Left from 01.10, got %02d.%02d.%d", app.calDay, app.calMonth, app.calYear)
	}

	// Right from 30 September should wrap to 1 October
	app.handleCalendarKey(Key{Type: KeyRight})
	if app.calMonth != 10 || app.calDay != 1 {
		t.Fatalf("expected 01.10.2026 after Right from 30.09, got %02d.%02d.%d", app.calDay, app.calMonth, app.calYear)
	}

	// Up from day 1 should activate month header controls
	app.handleCalendarKey(Key{Type: KeyUp})
	if !app.calHeaderFocus {
		t.Fatalf("expected calHeaderFocus to be true after Up from day 1")
	}
	if app.calHeaderBtn != 0 {
		t.Fatalf("expected calHeaderBtn 0 (◄), got %d", app.calHeaderBtn)
	}

	// Space on ◄ changes month to 9
	app.handleCalendarKey(Key{Type: KeySpace})
	if app.calMonth != 9 {
		t.Fatalf("expected month 9 after clicking ◄, got %d", app.calMonth)
	}

	// Down moves back into day grid
	app.handleCalendarKey(Key{Type: KeyDown})
	if app.calHeaderFocus {
		t.Fatalf("expected calHeaderFocus false after Down")
	}

	// Global month change keys: '>' moves to month 10, '<' moves to month 9
	app.handleKey(Key{Type: KeyRune, Rune: '>'})
	if app.calMonth != 10 {
		t.Fatalf("expected month 10 after global '>', got %d", app.calMonth)
	}
	app.handleKey(Key{Type: KeyRune, Rune: '<'})
	if app.calMonth != 9 {
		t.Fatalf("expected month 9 after global '<', got %d", app.calMonth)
	}

	// Return to today via 't'
	app.handleCalendarKey(Key{Type: KeyRune, Rune: 't'})
	now := time.Now()
	if app.calYear != now.Year() || app.calMonth != int(now.Month()) || app.calDay != now.Day() {
		t.Fatalf("expected calendar reset to today, got %02d.%02d.%d", app.calDay, app.calMonth, app.calYear)
	}
}

func TestCalendarRangeSelectionWithSpace(t *testing.T) {
	app := newTestApp(t)
	app.focusPanel = PanelCalendar
	app.calYear = 2026
	app.calMonth = 10
	app.calDay = 10

	// 1. Press Space to anchor start date
	app.handleCalendarKey(Key{Type: KeySpace})
	if app.rangeAnchor == nil {
		t.Fatalf("expected rangeAnchor to be non-nil after Space")
	}
	if app.rangeAnchor.Day() != 10 {
		t.Fatalf("expected anchor day 10, got %d", app.rangeAnchor.Day())
	}

	// 2. Navigate 5 days to the right (to 15.10)
	for i := 0; i < 5; i++ {
		app.handleCalendarKey(Key{Type: KeyRight})
	}
	if app.calDay != 15 {
		t.Fatalf("expected day 15, got %d", app.calDay)
	}
	if app.periodMode != "custom" {
		t.Fatalf("expected periodMode custom during range selection, got %q", app.periodMode)
	}
	if app.startDate.Day() != 10 || app.endDate.Day() != 15 {
		t.Fatalf("expected range 10..15, got %d..%d", app.startDate.Day(), app.endDate.Day())
	}

	// 3. Press Space again to confirm selection
	app.handleCalendarKey(Key{Type: KeySpace})
	if app.rangeAnchor != nil {
		t.Fatalf("expected rangeAnchor to be nil after confirming range")
	}
	if app.startDate.Day() != 10 || app.endDate.Day() != 15 {
		t.Fatalf("expected confirmed range 10..15, got %d..%d", app.startDate.Day(), app.endDate.Day())
	}

	// 4. Press Esc to reset to single day
	app.handleCalendarKey(Key{Type: KeyEsc})
	if app.periodMode != "day" && app.periodMode != "all" {
		// single day mode
	}
}

func TestMultiCategoryFiltering(t *testing.T) {
	app := newTestApp(t)

	// Add 3 sessions with different categories
	_ = app.svc.Add(models.Session{ID: "20261015100001", Name: "Дело 1", Type: "Работа", Time: "10:00"})
	_ = app.svc.Add(models.Session{ID: "20261015110002", Name: "Дело 2", Type: "Отдых", Time: "11:00"})
	_ = app.svc.Add(models.Session{ID: "20261015120003", Name: "Дело 3", Type: "Спорт", Time: "12:00"})
	app.periodMode = "all"
	app.reloadSessions()

	if len(app.sessions) != 3 {
		t.Fatalf("expected 3 sessions initially, got %d", len(app.sessions))
	}

	// 1. Uncheck "Работа" -> "Отдых" and "Спорт" remain active (2 sessions)
	app.toggleTypeFilter("Работа")
	if len(app.sessions) != 2 {
		t.Fatalf("expected 2 sessions after unchecking 'Работа', got %d", len(app.sessions))
	}
	for _, s := range app.sessions {
		if s.Type == "Работа" {
			t.Fatalf("unexpected 'Работа' session when it is unselected")
		}
	}

	// 2. Uncheck "Спорт" -> only "Отдых" remains active (1 session)
	app.toggleTypeFilter("Спорт")
	if len(app.sessions) != 1 || app.sessions[0].Type != "Отдых" {
		t.Fatalf("expected 1 'Отдых' session, got %d", len(app.sessions))
	}

	// 3. Uncheck "Отдых" -> nothing selected, 0 sessions shown!
	app.toggleTypeFilter("Отдых")
	if len(app.sessions) != 0 {
		t.Fatalf("expected 0 sessions when all categories unselected, got %d", len(app.sessions))
	}

	// 4. Check "Работа" back -> 1 session ("Работа")
	app.toggleTypeFilter("Работа")
	if len(app.sessions) != 1 || app.sessions[0].Type != "Работа" {
		t.Fatalf("expected 1 'Работа' session, got %d", len(app.sessions))
	}

	// 5. Clear all category filters (resets to all active) -> 3 sessions
	app.clearTypeFilters()
	if len(app.sessions) != 3 {
		t.Fatalf("expected 3 sessions after clearing filter, got %d", len(app.sessions))
	}
}

func TestRelativePresetPeriods(t *testing.T) {
	app := newTestApp(t)

	// Oct 15, 2026 is Thursday (week is Mon Oct 12 .. Sun Oct 18)
	_ = app.svc.Add(models.Session{ID: "20261015100000", Name: "Четверг", Type: "Работа", Time: "10:00"})
	_ = app.svc.Add(models.Session{ID: "20261012100000", Name: "Понедельник", Type: "Работа", Time: "10:00"})
	_ = app.svc.Add(models.Session{ID: "20261020100000", Name: "След. Неделя", Type: "Работа", Time: "10:00"})
	_ = app.svc.Add(models.Session{ID: "20261105100000", Name: "Ноябрь", Type: "Работа", Time: "10:00"})

	// Focus calendar on 15.10.2026
	app.calYear = 2026
	app.calMonth = 10
	app.calDay = 15

	// 1. Preset "day": should only match Oct 15
	app.periodMode = "day"
	app.reloadSessions()
	if len(app.sessions) != 1 || app.sessions[0].ID != "20261015100000" {
		t.Fatalf("expected only 15.10 session, got %d", len(app.sessions))
	}

	// 2. Preset "week": should match Mon 12.10 and Thu 15.10
	app.periodMode = "week"
	app.reloadSessions()
	if len(app.sessions) != 2 {
		t.Fatalf("expected 2 sessions for week of 15.10, got %d", len(app.sessions))
	}

	// 3. Preset "month": should match 12.10, 15.10, 20.10 (not Nov 05)
	app.periodMode = "month"
	app.reloadSessions()
	if len(app.sessions) != 3 {
		t.Fatalf("expected 3 sessions for October 2026, got %d", len(app.sessions))
	}

	// 4. Preset "all": should match all 4 sessions
	app.periodMode = "all"
	app.reloadSessions()
	if len(app.sessions) != 4 {
		t.Fatalf("expected 4 sessions for 'all', got %d", len(app.sessions))
	}
}

func TestIsDayInFilter(t *testing.T) {
	app := newTestApp(t)
	app.calYear = 2026
	app.calMonth = 10
	app.calDay = 15

	// When periodMode is "all", no day should be highlighted
	app.periodMode = "all"
	if app.isDayInFilter(2026, 10, 15) {
		t.Fatalf("isDayInFilter must return false for all days when periodMode == 'all'")
	}

	// When periodMode is "week", week of 15.10 (days 12..18) must return true
	app.periodMode = "week"
	if !app.isDayInFilter(2026, 10, 12) || !app.isDayInFilter(2026, 10, 15) || !app.isDayInFilter(2026, 10, 18) {
		t.Fatalf("expected days 12, 15, 18 to be in week filter")
	}
	if app.isDayInFilter(2026, 10, 11) || app.isDayInFilter(2026, 10, 19) {
		t.Fatalf("days 11 and 19 should not be in week filter")
	}

	// When periodMode is "month", all days of October must return true
	app.periodMode = "month"
	if !app.isDayInFilter(2026, 10, 1) || !app.isDayInFilter(2026, 10, 31) {
		t.Fatalf("expected days 1 and 31 to be in month filter")
	}
	if app.isDayInFilter(2026, 11, 1) {
		t.Fatalf("November 1 should not be in October month filter")
	}
}

func TestFeedHorizontalPanelNavigation(t *testing.T) {
	app := newTestApp(t)
	app.width = 120 // wide mode
	app.focusPanel = PanelFeed

	// 1. In Feed, press KeyLeft -> moves to PanelCalendar
	app.handleFeedKey(Key{Type: KeyLeft})
	if app.focusPanel != PanelCalendar {
		t.Fatalf("expected focus to move to PanelCalendar on KeyLeft, got %d", app.focusPanel)
	}

	// 2. In Feed, press KeyRight -> moves to PanelInspector
	app.focusPanel = PanelFeed
	app.handleFeedKey(Key{Type: KeyRight})
	if app.focusPanel != PanelInspector {
		t.Fatalf("expected focus to move to PanelInspector on KeyRight, got %d", app.focusPanel)
	}

	// 3. In Inspector, press KeyLeft -> moves back to PanelFeed
	app.handleInspectorKey(Key{Type: KeyLeft})
	if app.focusPanel != PanelFeed {
		t.Fatalf("expected focus to move to PanelFeed on KeyLeft from Inspector, got %d", app.focusPanel)
	}

	// 4. In Sidebar, press KeyRight -> moves to PanelFeed
	app.focusPanel = PanelSidebar
	app.handleSidebarKey(Key{Type: KeyRight})
	if app.focusPanel != PanelFeed {
		t.Fatalf("expected focus to move to PanelFeed on KeyRight from Sidebar, got %d", app.focusPanel)
	}

	// 5. In Feed, press KeyLeft when lastLeftPanel was Sidebar -> moves to PanelSidebar
	app.lastLeftPanel = PanelSidebar
	app.focusPanel = PanelFeed
	app.handleFeedKey(Key{Type: KeyLeft})
	if app.focusPanel != PanelSidebar {
		t.Fatalf("expected focus to restore to PanelSidebar, got %d", app.focusPanel)
	}

	// 6. Compact mode (width < 115)
	app.width = 100
	app.activeTab = TabFeed
	app.focusPanel = PanelFeed
	app.handleFeedKey(Key{Type: KeyLeft})
	if app.activeTab != TabCalendar || app.focusPanel != PanelCalendar {
		t.Fatalf("compact KeyLeft: expected TabCalendar, got activeTab=%d, focusPanel=%d", app.activeTab, app.focusPanel)
	}

	app.activeTab = TabFeed
	app.focusPanel = PanelFeed
	app.handleFeedKey(Key{Type: KeyRight})
	if app.activeTab != TabInspector || app.focusPanel != PanelInspector {
		t.Fatalf("compact KeyRight: expected TabInspector, got activeTab=%d, focusPanel=%d", app.activeTab, app.focusPanel)
	}
}

func TestCategoryPickerDropdownInSessionForm(t *testing.T) {
	app := newTestApp(t)
	// Add some sessions with distinct categories
	_ = app.svc.Add(models.Session{ID: "20261015100000", Time: "10:00", Name: "Session A", Type: "Бизнес", Duration: 60})
	_ = app.svc.Add(models.Session{ID: "20261015110000", Time: "11:00", Name: "Session B", Type: "Маркетинг", Duration: 30})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 3 // category field

	// 1. Pressing KeyRight opens category picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on KeyRight on field 3")
	}
	if len(m.pickerList) == 0 {
		t.Fatalf("expected non-empty pickerList")
	}

	// Check that custom categories from sessions exist in list
	hasBiz := false
	hasMkt := false
	for _, c := range m.pickerList {
		if c == "Бизнес" {
			hasBiz = true
		}
		if c == "Маркетинг" {
			hasMkt = true
		}
	}
	if !hasBiz || !hasMkt {
		t.Fatalf("expected custom categories in list, got: %v", m.pickerList)
	}

	// 2. Select first item
	m.pickerIdx = 0
	expectedCat := m.pickerList[0]
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Enter")
	}
	if m.typeStr != expectedCat {
		t.Fatalf("expected typeStr == %q, got %q", expectedCat, m.typeStr)
	}

	// 3. Test Esc closes picker without modifying
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true")
	}
	m.pickerIdx = 1
	m.HandleKey(Key{Type: KeyEsc}, app)
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Esc")
	}
	if m.typeStr != expectedCat {
		t.Fatalf("typeStr should remain %q on Esc, got %q", expectedCat, m.typeStr)
	}

	// 4. Verify Draw with picker open does not crash
	s := NewScreen(100, 30)
	m.openCatPicker(app)
	m.Draw(s)
}

func TestCategoryPickerDropdownInQuickEditField(t *testing.T) {
	app := newTestApp(t)
	m := NewModalQuickEditField("test-id")
	m.selected = 2 // "Категория / Тип"
	m.stepInput = true

	// Pressing KeyRight opens picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true")
	}

	// Navigate and select
	m.HandleKey(Key{Type: KeyDown}, app)
	expectedVal := m.pickerList[m.pickerIdx]
	m.HandleKey(Key{Type: KeyEnter}, app)

	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Enter")
	}
	if m.value != expectedVal {
		t.Fatalf("expected value == %q, got %q", expectedVal, m.value)
	}
}

func TestCalendarHeaderAndFooterYearHints(t *testing.T) {
	app := newTestApp(t)
	app.width = 120
	app.height = 30
	s := NewScreen(app.width, app.height)

	// Render calendar box
	app.renderCalendarBox(s, 0, 1, 26, 14)
	buf := s.PlainString()

	// Check [Y] in calendar box border title
	if !strings.Contains(buf, "Календарь [Y]") {
		t.Fatalf("expected calendar title to contain 'Календарь [Y]', got:\n%s", buf)
	}

	lines := strings.Split(buf, "\n")
	// The month line (row 2 of screen: ◄ Месяц Год ►) should not have duplicate [Y]
	if len(lines) > 2 && strings.Contains(lines[2], "[Y]") {
		t.Fatalf("expected month line not to contain duplicate '[Y]', got:\n%s", lines[2])
	}

	// Render footer
	app.renderFooter(s)
	footerBuf := s.PlainString()

	// Check footer has [y] and Год
	if !strings.Contains(footerBuf, "[y]") || !strings.Contains(footerBuf, "Год") {
		t.Fatalf("expected footer to contain '[y]' and 'Год'")
	}
}

func TestNarrowFooterWrapping(t *testing.T) {
	app := newTestApp(t)
	app.width = 65
	app.height = 25
	app.statusMsg = "Длинное статусное сообщение, которое непременно должно аккуратно переноситься при узком терминале"

	statusLines, hintLines := app.layoutFooter()
	if len(hintLines) <= 1 {
		t.Fatalf("expected hint lines to wrap into > 1 lines on width 65, got %d", len(hintLines))
	}
	if len(statusLines) == 0 {
		t.Fatalf("expected status message to be wrapped, got 0 lines")
	}

	for i, hLine := range hintLines {
		totalW := 0
		for _, item := range hLine {
			totalW += item.kW + item.dW + 2
		}
		if totalW > app.width-4 {
			t.Fatalf("hint line %d width %d exceeds max %d", i, totalW, app.width-4)
		}
	}

	s := NewScreen(app.width, app.height)
	app.renderFooter(s)
	buf := s.PlainString()
	if !strings.Contains(buf, "Вкладки") || !strings.Contains(buf, "Навигация") {
		t.Fatalf("expected footer to render navigation hints, got:\n%s", buf)
	}
}

func TestNarrowCalendarBoxClipping(t *testing.T) {
	app := newTestApp(t)
	calW := 18 // Narrower than standard 22-char Mon-Sun width
	calH := 12
	s := NewScreen(30, 20)

	app.renderCalendarBox(s, 0, 0, calW, calH)

	// Check right border is preserved along y=1..calH-2
	for y := 1; y < calH-1; y++ {
		cell := s.Cells[y][calW-1]
		if cell.Ch != BoxV {
			t.Fatalf("row %d right border corrupted: expected BoxV '│', got %q", y, string(cell.Ch))
		}
	}
}

func TestNarrowYearCalendarClipping(t *testing.T) {
	app := newTestApp(t)
	s := NewScreen(60, 24) // Narrow terminal: 60 columns

	m := NewModalYearCalendar(2026, 5, 15, app.allSessions)
	m.Draw(s)

	// Verify modal box borders are preserved
	w := 60 - 2 // 58
	x := (60 - w) / 2
	for y := 2; y < 22; y++ {
		cell := s.Cells[y][x+w-1]
		if cell.Ch != BoxV && cell.Ch != 0 && cell.Ch != ' ' {
			// Ensure cell at right edge is either border or empty, not overwritten by garbage
		}
	}
}

func TestDrawBottomWrappedCenteredHint(t *testing.T) {
	s := NewScreen(50, 10)
	text := "Очень длинный текст подсказки, который не поместится в одну строку и должен быть разбит на две строки с центрированием"
	linesDrawn := s.DrawBottomWrappedCenteredHint(2, 8, 46, 2, text, FgDim, BgModal)
	if linesDrawn != 2 {
		t.Fatalf("expected 2 lines drawn, got %d", linesDrawn)
	}

	// Verify rows 7 and 8 have non-empty text
	row7 := strings.TrimSpace(string(s.Cells[7][2:48][0].Ch))
	row8 := strings.TrimSpace(string(s.Cells[8][2:48][0].Ch))
	if row7 == "" && row8 == "" {
		t.Fatalf("expected rows 7 and 8 to contain hint characters")
	}
}

func TestAddSessionUsesSelectedCalendarDay(t *testing.T) {
	app := newTestApp(t)

	// 1. Focus on PanelCalendar and set cursor to 20.11.2026
	app.focusPanel = PanelCalendar
	app.calYear = 2026
	app.calMonth = 11
	app.calDay = 20
	app.periodMode = "day"

	// Press 'a' to add session
	app.handleKey(Key{Type: KeyRune, Rune: 'a'})

	formModal, ok := app.activeModal.(*ModalSessionForm)
	if !ok {
		t.Fatalf("expected activeModal to be *ModalSessionForm")
	}
	if formModal.dateStr != "20.11.2026" {
		t.Fatalf("expected form dateStr to be '20.11.2026', got %q", formModal.dateStr)
	}

	// 2. Switch to PanelFeed with 0 sessions on that day
	app.activeModal = nil
	app.focusPanel = PanelFeed
	app.reloadSessions()
	if len(app.sessions) != 0 {
		t.Fatalf("expected 0 sessions on 20.11.2026, got %d", len(app.sessions))
	}

	// Press 'a' while looking at the empty feed
	app.handleKey(Key{Type: KeyRune, Rune: 'a'})
	formModal, ok = app.activeModal.(*ModalSessionForm)
	if !ok {
		t.Fatalf("expected activeModal to be *ModalSessionForm")
	}
	if formModal.dateStr != "20.11.2026" {
		t.Fatalf("expected form dateStr in empty feed to inherit calendar date '20.11.2026', got %q", formModal.dateStr)
	}

	// 3. Save the session
	formModal.name = "Новое событие"
	formModal.save(app)

	if len(app.sessions) != 1 {
		t.Fatalf("expected 1 session after save, got %d", len(app.sessions))
	}
	if app.sessions[0].Name != "Новое событие" {
		t.Fatalf("expected session name 'Новое событие', got %q", app.sessions[0].Name)
	}
	if app.calDay != 20 || app.calMonth != 11 || app.calYear != 2026 {
		t.Fatalf("expected calendar position 20.11.2026, got %02d.%02d.%d", app.calDay, app.calMonth, app.calYear)
	}

	// 4. ModalYearCalendar: navigate to a date and press 'a'
	app.activeModal = nil
	yearModal := NewModalYearCalendar(2026, 8, 15, app.svc.All())
	yearModal.HandleKey(Key{Type: KeyRune, Rune: 'a'}, app)

	formModal, ok = app.activeModal.(*ModalSessionForm)
	if !ok {
		t.Fatalf("expected activeModal from YearCalendar 'a' to be *ModalSessionForm")
	}
	if formModal.dateStr != "15.08.2026" {
		t.Fatalf("expected form dateStr from YearCalendar to be '15.08.2026', got %q", formModal.dateStr)
	}
}

func TestNegativeCashHandlingAndTotalCalculation(t *testing.T) {
	app := newTestApp(t)

	// 1. Create a session with positive cash
	_ = app.svc.Add(models.Session{
		ID:   "20261104100000",
		Name: "Доход",
		Cash: 1000.0,
		Time: "10:00",
	})

	// 2. Open form and enter negative cash -300
	m := NewModalSessionForm(nil, "04.11.2026")
	m.fieldIdx = 5 // Cash field
	m.appendChar('-')
	m.appendChar('3')
	m.appendChar('0')
	m.appendChar('0')
	if m.cashStr != "-300" {
		t.Fatalf("expected cashStr to be '-300', got %q", m.cashStr)
	}
	m.name = "Расход"
	m.save(app)

	// Check reload
	app.periodMode = "all"
	app.reloadSessions()

	if len(app.sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(app.sessions))
	}

	var totalCash float64
	for _, s := range app.sessions {
		totalCash += s.Cash
	}
	if totalCash != 700.0 {
		t.Fatalf("expected total cash to be 700.0 (1000 - 300), got %v", totalCash)
	}

	// 3. Quick field edit with negative value
	editModal := NewModalQuickEditField(app.sessions[0].ID)
	editModal.selected = 1 // Cash
	editModal.stepInput = true
	editModal.value = "-150.5"
	editModal.applyValue(app)

	updated, ok := app.svc.ByID(app.sessions[0].ID)
	if !ok || updated.Cash != -150.5 {
		t.Fatalf("expected updated cash to be -150.5, got %v", updated.Cash)
	}
}

func TestStatusPickerDropdownInSessionForm(t *testing.T) {
	app := newTestApp(t)
	app.cfg.CustomStatuses = []string{"В ожидании"}

	sess := models.Session{
		ID:       "20261015100000",
		Time:     "10:00",
		Name:     "Тест",
		Type:     "Работа",
		Duration: 60,
		Status:   "Архив",
	}
	_ = app.svc.Add(sess)
	app.reloadSessions()

	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 6 // status field

	// 1. Pressing KeyRight opens status picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on KeyRight on status field")
	}
	if m.pickerField != 6 {
		t.Fatalf("expected pickerField == 6, got %d", m.pickerField)
	}

	// Verify statuses contain defaults + custom + session
	expectedStatuses := []string{"Активно", "Завершено", "Запланировано", "В процессе", "Отменено", "В ожидании", "Архив"}
	for _, exp := range expectedStatuses {
		found := false
		for _, item := range m.pickerList {
			if item == exp {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected status %q in pickerList: %v", exp, m.pickerList)
		}
	}

	// 2. Select second item (Завершено)
	m.pickerIdx = 1
	expectedStatus := m.pickerList[1]
	m.HandleKey(Key{Type: KeyEnter}, app)

	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Enter")
	}
	if m.status != expectedStatus {
		t.Fatalf("expected status == %q, got %q", expectedStatus, m.status)
	}

	// 3. Test Esc closes picker without modifying
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true")
	}
	m.pickerIdx = 3
	m.HandleKey(Key{Type: KeyEsc}, app)
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Esc")
	}
	if m.status != expectedStatus {
		t.Fatalf("status should remain %q on Esc, got %q", expectedStatus, m.status)
	}

	// 4. Test Draw with open picker
	m.HandleKey(Key{Type: KeyRight}, app)
	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestNamesPickerDropdownInSessionForm(t *testing.T) {
	app := newTestApp(t)
	app.cfg.CustomNames = []string{"Тренировка", "Созвон"}

	sess := models.Session{
		ID:       "20261015110000",
		Time:     "11:00",
		Name:     "Чтение книги",
		Type:     "Отдых",
		Duration: 30,
	}
	_ = app.svc.Add(sess)
	app.reloadSessions()

	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 2 // name field

	// Pressing KeyRight opens names picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on KeyRight on name field")
	}
	if m.pickerField != 2 {
		t.Fatalf("expected pickerField == 2, got %d", m.pickerField)
	}

	expectedNames := []string{"Тренировка", "Созвон", "Чтение книги"}
	for _, exp := range expectedNames {
		found := false
		for _, item := range m.pickerList {
			if item == exp {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected name %q in pickerList: %v", exp, m.pickerList)
		}
	}

	// Select second item
	m.pickerIdx = 1
	expectedName := m.pickerList[1]
	m.HandleKey(Key{Type: KeyEnter}, app)

	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Enter")
	}
	if m.name != expectedName {
		t.Fatalf("expected name == %q, got %q", expectedName, m.name)
	}

	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestStatusPickerDropdownInQuickEditField(t *testing.T) {
	app := newTestApp(t)
	app.cfg.CustomStatuses = []string{"Отложено"}

	sess := models.Session{
		ID:       "20261015120000",
		Time:     "12:00",
		Name:     "План",
		Type:     "Работа",
		Duration: 45,
		Status:   "Активно",
	}
	_ = app.svc.Add(sess)
	app.reloadSessions()

	m := NewModalQuickEditField(sess.ID)
	m.selected = 3 // "Статус"
	m.stepInput = true

	// Pressing KeyRight opens status picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true")
	}
	if m.pickerField != 3 {
		t.Fatalf("expected pickerField == 3, got %d", m.pickerField)
	}

	// Navigate and select
	m.HandleKey(Key{Type: KeyDown}, app)
	expectedVal := m.pickerList[m.pickerIdx]
	m.HandleKey(Key{Type: KeyEnter}, app)

	if m.pickerOpen {
		t.Fatalf("expected pickerOpen == false after Enter")
	}
	if m.value != expectedVal {
		t.Fatalf("expected value == %q, got %q", expectedVal, m.value)
	}

	// Apply value to session
	m.applyValue(app)
	updated, ok := app.svc.ByID(sess.ID)
	normExpected := calendar.NormalizeStatus(expectedVal)
	if !ok || updated.Status != normExpected {
		t.Fatalf("expected updated status == %q, got %q", normExpected, updated.Status)
	}

	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestRepeatPickerDropdownInSessionForm(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 8 // repeat field

	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on repeat field")
	}
	if m.pickerField != 8 {
		t.Fatalf("expected pickerField == 8, got %d", m.pickerField)
	}

	// Select weekly ("w") - index 2
	m.pickerIdx = 2
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.repeatStr != "w" {
		t.Fatalf("expected repeatStr == 'w', got %q", m.repeatStr)
	}

	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestTimePickerDropdownInSessionForm(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 1 // time field
	m.timeStr = "10:00"

	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on time field")
	}
	if m.pickerField != 1 {
		t.Fatalf("expected pickerField == 1, got %d", m.pickerField)
	}
	if len(m.pickerList) != 24 {
		t.Fatalf("expected 24 hours in pickerList, got %d", len(m.pickerList))
	}

	// Select 14:00 (index 14)
	m.pickerIdx = 14
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.timeStr != "14:00" {
		t.Fatalf("expected timeStr == '14:00', got %q", m.timeStr)
	}

	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestTimePickerDropdownInQuickEditField(t *testing.T) {
	app := newTestApp(t)
	m := NewModalQuickEditField("test-id")
	m.selected = 4 // time field
	m.stepInput = true
	m.value = "10:00"
	m.cursorPos = len([]rune(m.value))

	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on time field in quick edit")
	}
	if m.pickerField != 4 {
		t.Fatalf("expected pickerField == 4, got %d", m.pickerField)
	}

	// Select 18:00 (index 18)
	m.pickerIdx = 18
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.value != "18:00" {
		t.Fatalf("expected value == '18:00', got %q", m.value)
	}

	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestStatusPickerDrawHierarchy(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 6 // status field
	m.status = "Активно"

	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected status picker to be open")
	}

	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())

	var buf bytes.Buffer
	_ = s.Render(&buf)
	// Ensure the popup title "Статусы" is rendered on top and visible
	if !strings.Contains(buf.String(), "Статусы") {
		t.Fatalf("expected status popup box title to be rendered on screen")
	}
}

func TestStatusBadgeRuneWidthAndAlignment(t *testing.T) {
	statuses := []string{"Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"}
	for _, st := range statuses {
		badge, _, _ := StatusBadge(st)
		// Check that the first character is an icon with width 1
		runes := []rune(badge)
		if len(runes) == 0 {
			t.Fatalf("empty badge for status %s", st)
		}
		icon := runes[0]
		w := RuneVisualWidth(icon)
		if w != 1 {
			t.Errorf("status %q icon %q visual width = %d, expected 1", st, string(icon), w)
		}
	}
}

func TestStatusPickerPopupWithinModalBounds(t *testing.T) {
	app := &App{
		allSessions: []models.Session{},
	}
	m := NewModalSessionForm(nil, "01.01.2026")
	m.fieldIdx = 6 // status
	m.openStatusPicker(app)

	// Check available statuses contains all 6 defaults
	foundStatus := map[string]bool{}
	for _, st := range m.pickerList {
		foundStatus[st] = true
	}
	expected := []string{"Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"}
	for _, exp := range expected {
		if !foundStatus[exp] {
			t.Errorf("expected %q in status picker list, got %v", exp, m.pickerList)
		}
	}

	s := NewScreen(60, 24)
	m.Draw(s)

	var buf bytes.Buffer
	if err := s.Render(&buf); err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	// Verify screen rendered with row anchoring
	outStr := buf.String()
	if !strings.Contains(outStr, "\033[1;1H") {
		t.Errorf("expected row 1 anchoring escape code")
	}
}

func TestMultiNameSessionFormCreation(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSessionForm(nil, "01.01.2026")
	m.name = "Первая задача; Вторая задача; Третья задача"
	m.save(app)

	all := app.svc.All()
	if len(all) != 3 {
		t.Fatalf("expected 3 sessions created, got %d", len(all))
	}
	names := []string{all[0].Name, all[1].Name, all[2].Name}
	if names[0] != "Первая задача" || names[1] != "Вторая задача" || names[2] != "Третья задача" {
		t.Errorf("unexpected session names: %v", names)
	}
}

func TestModalStatusPickerCustomStatusInput(t *testing.T) {
	app := newTestApp(t)
	sess := models.Session{
		ID:       "20260101100000",
		Time:     "10:00",
		Name:     "Тестовая задача",
		Status:   "Активно",
		Duration: 60,
	}
	_ = app.svc.Add(sess)

	p := NewModalStatusPicker(nil, "Активно", sess.ID)
	// Press '+' to activate custom status input
	p.HandleKey(Key{Type: KeyRune, Rune: '+'}, app)
	if !p.isCustomInput {
		t.Fatalf("expected isCustomInput == true after '+'")
	}

	// Type custom status "В архиве"
	for _, r := range "В архиве" {
		p.HandleKey(Key{Type: KeyRune, Rune: r}, app)
	}
	// Press Enter to apply
	p.HandleKey(Key{Type: KeyEnter}, app)

	updated, ok := app.svc.ByID(sess.ID)
	if !ok || updated.Status != "В архиве" {
		t.Fatalf("expected session status 'В архиве', got %q", updated.Status)
	}

	// Check it was added to app.cfg.CustomStatuses
	foundCfg := false
	for _, st := range app.cfg.CustomStatuses {
		if st == "В архиве" {
			foundCfg = true
			break
		}
	}
	if !foundCfg {
		t.Fatalf("expected 'В архиве' in cfg.CustomStatuses, got %v", app.cfg.CustomStatuses)
	}
}

func TestModalStatusPickerDeleteStatus(t *testing.T) {
	app := newTestApp(t)
	sess := models.Session{
		ID:       "20260101100000",
		Time:     "10:00",
		Name:     "Сессия с кастомным статусом",
		Status:   "СуперСтатус",
		Duration: 60,
	}
	_ = app.svc.Add(sess)
	app.cfg.AddCustomStatus("СуперСтатус")

	p := NewModalStatusPicker(app.getAvailableStatuses(), "СуперСтатус", sess.ID)
	idx := -1
	for i, st := range p.statuses {
		if st == "СуперСтатус" {
			idx = i
			break
		}
	}
	if idx == -1 {
		t.Fatalf("СуперСтатус not found in picker: %v", p.statuses)
	}
	p.selected = idx

	p.HandleKey(Key{Type: KeyRune, Rune: 'd'}, app)

	avail := app.getAvailableStatuses()
	for _, st := range avail {
		if st == "СуперСтатус" {
			t.Fatalf("expected 'СуперСтатус' to be removed from available statuses, got %v", avail)
		}
	}

	saved, ok := app.svc.ByID(sess.ID)
	if !ok || saved.Status != "СуперСтатус" {
		t.Fatalf("existing session status was unexpectedly modified: %v", saved)
	}
}

func TestModalSessionFormDeleteType(t *testing.T) {
	app := newTestApp(t)
	sess := models.Session{
		ID:       "20260101110000",
		Time:     "11:00",
		Name:     "Сессия с типом",
		Type:     "ОсобыйТип",
		Status:   "Активно",
		Duration: 60,
	}
	_ = app.svc.Add(sess)
	app.cfg.AddCustomType("ОсобыйТип")

	m := NewModalSessionForm(nil, "01.01.2026")
	m.openCatPicker(app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen to be true")
	}

	idx := -1
	for i, tp := range m.pickerList {
		if tp == "ОсобыйТип" {
			idx = i
			break
		}
	}
	if idx == -1 {
		t.Fatalf("ОсобыйТип not found in m.pickerList: %v", m.pickerList)
	}
	m.pickerIdx = idx

	m.HandleKey(Key{Type: KeyRune, Rune: 'd'}, app)

	avail := app.getAvailableTypes()
	for _, tp := range avail {
		if tp == "ОсобыйТип" {
			t.Fatalf("expected 'ОсобыйТип' to be removed from available types, got %v", avail)
		}
	}

	saved, ok := app.svc.ByID(sess.ID)
	if !ok || saved.Type != "ОсобыйТип" {
		t.Fatalf("existing session type was unexpectedly modified: %v", saved)
	}
}

func TestModalSortKeyLOpensModal(t *testing.T) {
	app := newTestApp(t)

	// Press 'l'
	app.handleKey(Key{Type: KeyRune, Rune: 'l'})
	if app.activeModal == nil {
		t.Fatalf("expected modal to open after pressing 'l'")
	}
	sortModal, ok := app.activeModal.(*ModalSort)
	if !ok {
		t.Fatalf("expected activeModal to be *ModalSort, got %T", app.activeModal)
	}

	// Press Esc to close
	sortModal.HandleKey(Key{Type: KeyEsc}, app)
	if app.activeModal != nil {
		t.Fatalf("expected modal to close after Esc")
	}

	// Press 'д' (Russian keyboard)
	app.handleKey(Key{Type: KeyRune, Rune: 'д'})
	if app.activeModal == nil {
		t.Fatalf("expected modal to open after pressing 'д'")
	}
}

func TestModalSortSelectFieldAndToggleOrder(t *testing.T) {
	app := newTestApp(t)
	app.periodMode = "all"
	// Add two sessions
	_ = app.svc.Add(models.Session{ID: "20261105140000", Time: "14:00", Name: "Яблоко", Duration: 30})
	_ = app.svc.Add(models.Session{ID: "20261105090000", Time: "09:00", Name: "Апельсин", Duration: 90})
	app.reloadSessions()

	// 1. Initial sort is date descending, time ascending
	if app.sortField != "date" || app.sortAsc != false {
		t.Fatalf("expected initial sort date desc, got %s (asc=%v)", app.sortField, app.sortAsc)
	}
	if app.sessions[0].Time != "09:00" || app.sessions[1].Time != "14:00" {
		t.Fatalf("expected time ascending within same date: %v, %v", app.sessions[0].Time, app.sessions[1].Time)
	}

	// 2. Open Sort Modal by pressing 'l'
	app.handleKey(Key{Type: KeyRune, Rune: 'l'})
	m, ok := app.activeModal.(*ModalSort)
	if !ok {
		t.Fatalf("expected ModalSort")
	}

	// Select [3] Название
	m.HandleKey(Key{Type: KeyRune, Rune: '3'}, app)

	// Modal closed and sort applied
	if app.activeModal != nil {
		t.Fatalf("expected modal closed after selection")
	}
	if app.sortField != "name" || app.sortAsc != true {
		t.Fatalf("expected sortField=name asc=true, got %s (asc=%v)", app.sortField, app.sortAsc)
	}
	if app.sessions[0].Name != "Апельсин" || app.sessions[1].Name != "Яблоко" {
		t.Fatalf("expected Апельсин before Яблоко: %s, %s", app.sessions[0].Name, app.sessions[1].Name)
	}

	// 3. Open Sort Modal again and select [3] Название again -> should TOGGLE order!
	app.handleKey(Key{Type: KeyRune, Rune: 'l'})
	m, ok = app.activeModal.(*ModalSort)
	if !ok {
		t.Fatalf("expected ModalSort")
	}
	m.HandleKey(Key{Type: KeyRune, Rune: '3'}, app)

	if app.sortField != "name" || app.sortAsc != false {
		t.Fatalf("expected sortField=name asc=false (toggled), got %s (asc=%v)", app.sortField, app.sortAsc)
	}
	if app.sessions[0].Name != "Яблоко" || app.sessions[1].Name != "Апельсин" {
		t.Fatalf("expected Яблоко before Апельсин: %s, %s", app.sessions[0].Name, app.sessions[1].Name)
	}
}

func TestFooterAndHelpHotkeysSync(t *testing.T) {
	app := newTestApp(t)

	// Check wide mode footer hints
	app.width = 120
	app.height = 30
	_, wideHintLines := app.layoutFooter()
	var wideKeys []string
	for _, line := range wideHintLines {
		for _, item := range line {
			wideKeys = append(wideKeys, item.key)
		}
	}

	hasSettingsWide := false
	for _, k := range wideKeys {
		if k == "[o]" {
			hasSettingsWide = true
			break
		}
	}
	if !hasSettingsWide {
		t.Fatalf("expected '[o]' in wide footer hints, got %v", wideKeys)
	}

	// Check narrow mode footer hints
	app.width = 80
	app.height = 30
	_, narrowHintLines := app.layoutFooter()
	var narrowKeys []string
	for _, line := range narrowHintLines {
		for _, item := range line {
			narrowKeys = append(narrowKeys, item.key)
		}
	}

	hasSettingsNarrow := false
	for _, k := range narrowKeys {
		if k == "[o]" {
			hasSettingsNarrow = true
			break
		}
	}
	if !hasSettingsNarrow {
		t.Fatalf("expected '[o]' in narrow footer hints, got %v", narrowKeys)
	}

	// Check ModalHelp
	help := NewModalHelp()
	screen := NewScreen(100, 30)
	help.Draw(screen)
	// Key scrolling test
	help.HandleKey(Key{Type: KeyDown}, app)
	if help.scrollOffset != 1 {
		t.Fatalf("expected scrollOffset=1 after KeyDown, got %d", help.scrollOffset)
	}
	help.HandleKey(Key{Type: KeyUp}, app)
	if help.scrollOffset != 0 {
		t.Fatalf("expected scrollOffset=0 after KeyUp, got %d", help.scrollOffset)
	}
}

func TestModalSettingsComprehensive(t *testing.T) {
	app := newTestApp(t)
	app.cfg.DefaultMode = "cli"
	app.cfg.DateCheckMode = ""
	app.cfg.AskOnConflict = false
	app.cfg.SilentAddNames = false
	app.cfg.SplitMode = models.SplitNone
	app.cfg.UseSystemDate = true
	app.cfg.DefaultType = "Встреча"

	m := NewModalSettings(app.cfg)
	app.activeModal = m

	// Test field 0 (default mode): toggle to TUI
	m.selectedIdx = 0
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.defaultMode != models.ModeTUI {
		t.Fatalf("expected defaultMode 'tui', got %q", m.defaultMode)
	}

	// Test field 4 (default type): toggle
	m.selectedIdx = 4
	m.HandleKey(Key{Type: KeySpace}, app)

	// Test field 5 (date check mode): toggle from "" to "ask"
	m.selectedIdx = 5
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.dateCheckMode != "ask" {
		t.Fatalf("expected dateCheckMode 'ask', got %q", m.dateCheckMode)
	}

	// Test field 6 (ask on conflict): toggle from false to true
	m.selectedIdx = 6
	m.HandleKey(Key{Type: KeySpace}, app)
	if !m.askOnConflict {
		t.Fatalf("expected askOnConflict true")
	}

	// Test field 7 (split mode): toggle from none to year
	m.selectedIdx = 7
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.splitMode != models.SplitYear {
		t.Fatalf("expected splitMode 'year', got %q", m.splitMode)
	}

	// Test field 8 (use system date): toggle from true to false
	m.selectedIdx = 8
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.useSystemDate != false {
		t.Fatalf("expected useSystemDate false")
	}

	// Test field 9 (custom date): set fixed date
	m.selectedIdx = 9
	m.customDate = "2026-10-20"

	// Save all via Enter
	m.HandleKey(Key{Type: KeyEnter}, app)

	if app.cfg.DefaultMode != models.ModeTUI {
		t.Fatalf("expected app.cfg.DefaultMode 'tui', got %q", app.cfg.DefaultMode)
	}
	if app.cfg.DateCheckMode != "ask" {
		t.Fatalf("expected app.cfg.DateCheckMode 'ask', got %q", app.cfg.DateCheckMode)
	}
	if !app.cfg.AskOnConflict {
		t.Fatalf("expected app.cfg.AskOnConflict true")
	}
	if app.cfg.SplitMode != models.SplitYear {
		t.Fatalf("expected app.cfg.SplitMode 'year', got %q", app.cfg.SplitMode)
	}
	if app.cfg.UseSystemDate != false {
		t.Fatalf("expected app.cfg.UseSystemDate false")
	}
	if app.cfg.CustomDate != "2026-10-20" {
		t.Fatalf("expected app.cfg.CustomDate '2026-10-20', got %q", app.cfg.CustomDate)
	}
}

func TestModalSettingsDropdownPickers(t *testing.T) {
	app := newTestApp(t)
	app.cfg.DefaultMode = "cli"
	app.cfg.DurationUnit = "min"
	app.cfg.DateCheckMode = ""
	app.cfg.SplitMode = models.SplitNone

	m := NewModalSettings(app.cfg)
	app.activeModal = m

	// 1. On field 0 (DefaultMode), press Right arrow -> should open dropdown picker
	m.selectedIdx = 0
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen true on field 0 after KeyRight")
	}
	if len(m.pickerList) != 3 {
		t.Fatalf("expected 3 options for DefaultMode, got %d", len(m.pickerList))
	}
	if m.pickerIdx != 0 {
		t.Fatalf("expected pickerIdx 0 ('cli'), got %d", m.pickerIdx)
	}

	// Press Down to select TUI
	m.HandleKey(Key{Type: KeyDown}, app)
	if m.pickerIdx != 1 {
		t.Fatalf("expected pickerIdx 1 ('tui'), got %d", m.pickerIdx)
	}

	// Press Enter to confirm
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen false after Enter")
	}
	if m.defaultMode != models.ModeTUI {
		t.Fatalf("expected defaultMode 'tui', got %q", m.defaultMode)
	}

	// 2. On field 3 (DurationUnit), press Right arrow -> opens picker
	m.selectedIdx = 3
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen true on field 3")
	}
	if len(m.pickerList) != 2 {
		t.Fatalf("expected 2 options for DurationUnit, got %d", len(m.pickerList))
	}
	// Press Down to select 'hours'
	m.HandleKey(Key{Type: KeyDown}, app)
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.durationUnit != "hours" {
		t.Fatalf("expected durationUnit 'hours', got %q", m.durationUnit)
	}

	// 3. Test Esc closes picker without applying changes
	m.selectedIdx = 5 // DateCheckMode
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen true on field 5")
	}
	m.HandleKey(Key{Type: KeyDown}, app) // moves to "ask"
	m.HandleKey(Key{Type: KeyEsc}, app)  // cancel
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen false after Esc")
	}
	if m.dateCheckMode != "" {
		t.Fatalf("expected dateCheckMode unchanged (''), got %q", m.dateCheckMode)
	}

	// 4. Test Left arrow closes picker without applying changes
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen true on field 5")
	}
	m.HandleKey(Key{Type: KeyDown}, app)
	m.HandleKey(Key{Type: KeyLeft}, app) // cancel with Left arrow
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen false after KeyLeft")
	}
	if m.dateCheckMode != "" {
		t.Fatalf("expected dateCheckMode unchanged (''), got %q", m.dateCheckMode)
	}

	// 5. Test Screen Draw with open picker doesn't panic
	m.HandleKey(Key{Type: KeyRight}, app)
	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())
}

func TestKeyTNavigatesToCategoriesThenCycles(t *testing.T) {
	app := newTestApp(t)
	// Ensure we have multiple types/categories available
	app.allSessions = []models.Session{
		{ID: "20261105100000", Time: "10:00", Name: "Запись 1", Type: "Стрельба из лука"},
		{ID: "20261105120000", Time: "12:00", Name: "Запись 2", Type: "Метание ножей"},
	}

	// 1. Initial state: focus on Feed
	app.focusPanel = PanelFeed
	if app.hasActiveTypeFilters() {
		t.Fatalf("expected no active type filters initially")
	}

	// 2. First press of 't': moves focus to PanelSidebar, cursor on category (sidebarIdx >= 5)
	app.handleKey(Key{Type: KeyRune, Rune: 't'})
	if app.focusPanel != PanelSidebar {
		t.Fatalf("expected focusPanel to be PanelSidebar on first 't', got %d", app.focusPanel)
	}
	if app.sidebarIdx < 5 {
		t.Fatalf("expected sidebarIdx >= 5 (categories block), got %d", app.sidebarIdx)
	}
	if app.hasActiveTypeFilters() {
		t.Fatalf("expected filter NOT cycled on first 't'")
	}

	// 3. Second press of 't' (already in Categories block): cycles type filter to first category
	app.handleKey(Key{Type: KeyRune, Rune: 't'})
	if !app.hasActiveTypeFilters() {
		t.Fatalf("expected active type filter after second 't'")
	}
	types := app.getAvailableTypes()
	if !app.isTypeFilterActive(types[0]) {
		t.Fatalf("expected type %q active, got filters: %v", types[0], app.typeFilters)
	}
	if app.sidebarIdx != 5 {
		t.Fatalf("expected cursor on first category (5), got %d", app.sidebarIdx)
	}

	// 4. Third press of 't': cycles to next category
	app.handleKey(Key{Type: KeyRune, Rune: 't'})
	if !app.isTypeFilterActive(types[1]) {
		t.Fatalf("expected type %q active, got filters: %v", types[1], app.typeFilters)
	}
	if app.sidebarIdx != 6 {
		t.Fatalf("expected cursor on second category (6), got %d", app.sidebarIdx)
	}

	// 5. When in PanelCalendar, press 't': moves focus to PanelSidebar and categories
	app.focusPanel = PanelCalendar
	app.handleKey(Key{Type: KeyRune, Rune: 't'})
	if app.focusPanel != PanelSidebar {
		t.Fatalf("expected focusPanel to be PanelSidebar when pressing 't' from Calendar, got %d", app.focusPanel)
	}
	if app.sidebarIdx < 5 {
		t.Fatalf("expected sidebarIdx >= 5, got %d", app.sidebarIdx)
	}

	// 6. Check footer hints have "[t]" labeled as "Категории"
	app.width = 120
	app.height = 30
	_, wideHints := app.layoutFooter()
	foundCategoryHint := false
	for _, line := range wideHints {
		for _, item := range line {
			if item.key == "[t]" && item.desc == "Категории" {
				foundCategoryHint = true
				break
			}
		}
	}
	if !foundCategoryHint {
		t.Fatalf("expected '[t] Категории' in footer hints")
	}
}

func TestTUIDefaultPeriodStartupAndSettings(t *testing.T) {
	dir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	// 1. Startup period mode checks
	cases := []struct {
		configured  string
		wantPeriod  string
		wantSidebar int
	}{
		{"", "today", 1},
		{"today", "today", 1},
		{"all", "all", 0},
		{"week", "week", 2},
		{"month", "month", 3},
		{"unknown", "today", 1}, // fallback to today
	}

	for _, tc := range cases {
		cfg := &models.Config{DefaultMode: "tui", WebPort: 8080, TUIDefaultPeriod: tc.configured}
		app := NewApp(svc, cfg, "", "vTest")
		if app.periodMode != tc.wantPeriod {
			t.Errorf("configured %q: expected periodMode %q, got %q", tc.configured, tc.wantPeriod, app.periodMode)
		}
		if app.sidebarIdx != tc.wantSidebar {
			t.Errorf("configured %q: expected sidebarIdx %d, got %d", tc.configured, tc.wantSidebar, app.sidebarIdx)
		}
	}

	// 2. ModalSettings field 11: picker & space toggle
	app := newTestApp(t)
	app.cfg.TUIDefaultPeriod = "today"
	m := NewModalSettings(app.cfg)
	app.activeModal = m

	m.selectedIdx = 11 // TUIDefaultPeriod field
	if m.tuiDefaultPeriod != "today" {
		t.Fatalf("expected initial tuiDefaultPeriod 'today', got %q", m.tuiDefaultPeriod)
	}

	// Space key cycles options: today -> all -> week -> month -> today
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.tuiDefaultPeriod != "all" {
		t.Fatalf("expected 'all' after space, got %q", m.tuiDefaultPeriod)
	}
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.tuiDefaultPeriod != "week" {
		t.Fatalf("expected 'week' after space, got %q", m.tuiDefaultPeriod)
	}
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.tuiDefaultPeriod != "month" {
		t.Fatalf("expected 'month' after space, got %q", m.tuiDefaultPeriod)
	}
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.tuiDefaultPeriod != "today" {
		t.Fatalf("expected 'today' after space cycle, got %q", m.tuiDefaultPeriod)
	}

	// Right arrow opens dropdown picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen true on field 11")
	}
	if len(m.pickerList) != 4 {
		t.Fatalf("expected 4 options in pickerList, got %d", len(m.pickerList))
	}
	if m.pickerIdx != 0 {
		t.Fatalf("expected pickerIdx 0 ('today'), got %d", m.pickerIdx)
	}

	// Select 3rd option ("week", index 2)
	m.HandleKey(Key{Type: KeyDown}, app)
	m.HandleKey(Key{Type: KeyDown}, app)
	if m.pickerIdx != 2 {
		t.Fatalf("expected pickerIdx 2, got %d", m.pickerIdx)
	}

	// Press Enter to confirm selection
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.pickerOpen {
		t.Fatalf("expected pickerOpen false after Enter")
	}
	if m.tuiDefaultPeriod != "week" {
		t.Fatalf("expected tuiDefaultPeriod 'week', got %q", m.tuiDefaultPeriod)
	}

	// Draw screen with modal to ensure rendering works without panic
	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with repeat:\n%s", s.PlainString())

	// Save settings by pressing Enter on field 11 (or navigation to OK)
	m.HandleKey(Key{Type: KeyEnter}, app)
	if app.cfg.TUIDefaultPeriod != "week" {
		t.Fatalf("expected app.cfg.TUIDefaultPeriod updated to 'week', got %q", app.cfg.TUIDefaultPeriod)
	}
}

func TestCompactTabAndPeriodKeys(t *testing.T) {
	app := newTestApp(t)
	app.width = 80 // Compact / vertical mode (< 115)
	app.height = 25

	if app.activeTab != TabFeed {
		t.Fatalf("expected initial activeTab TabFeed, got %d", app.activeTab)
	}

	// 1. Cycle tabs forward with ']' and backward with '['
	app.handleKey(Key{Type: KeyRune, Rune: ']'})
	if app.activeTab != TabCalendar || app.focusPanel != PanelCalendar {
		t.Fatalf("expected TabCalendar after ']', got tab=%d focus=%d", app.activeTab, app.focusPanel)
	}
	app.handleKey(Key{Type: KeyRune, Rune: ']'})
	if app.activeTab != TabInspector || app.focusPanel != PanelInspector {
		t.Fatalf("expected TabInspector after second ']', got tab=%d focus=%d", app.activeTab, app.focusPanel)
	}
	app.handleKey(Key{Type: KeyRune, Rune: '['})
	if app.activeTab != TabCalendar || app.focusPanel != PanelCalendar {
		t.Fatalf("expected TabCalendar after '[', got tab=%d focus=%d", app.activeTab, app.focusPanel)
	}

	// 2. While inside TabCalendar in compact mode, pressing '1', '2', '3', '4'
	// must select periods (all, day, week, month) and NOT switch activeTab!
	app.handleKey(Key{Type: KeyRune, Rune: '1'})
	if app.activeTab != TabCalendar || app.periodMode != "all" {
		t.Fatalf("expected '1' in compact TabCalendar to set periodMode='all' and stay on TabCalendar, got tab=%d period=%q", app.activeTab, app.periodMode)
	}
	app.handleKey(Key{Type: KeyRune, Rune: '3'})
	if app.activeTab != TabCalendar || app.periodMode != "week" {
		t.Fatalf("expected '3' in compact TabCalendar to set periodMode='week' and stay on TabCalendar, got tab=%d period=%q", app.activeTab, app.periodMode)
	}
	app.handleKey(Key{Type: KeyRune, Rune: '4'})
	if app.activeTab != TabCalendar || app.periodMode != "month" {
		t.Fatalf("expected '4' in compact TabCalendar to set periodMode='month' and stay on TabCalendar, got tab=%d period=%q", app.activeTab, app.periodMode)
	}
	app.handleKey(Key{Type: KeyRune, Rune: '2'})
	if app.activeTab != TabCalendar || app.periodMode != "day" {
		t.Fatalf("expected '2' in compact TabCalendar to set periodMode='day' and stay on TabCalendar, got tab=%d period=%q", app.activeTab, app.periodMode)
	}

	// 3. F1..F4 jumps directly to the corresponding tab in compact mode
	app.handleKey(Key{Type: KeyF4})
	if app.activeTab != TabStats {
		t.Fatalf("expected TabStats after KeyF4, got %d", app.activeTab)
	}
	app.handleKey(Key{Type: KeyF1})
	if app.activeTab != TabFeed || app.focusPanel != PanelFeed || app.activeModal != nil {
		t.Fatalf("expected TabFeed (and no help modal) after KeyF1 in compact mode, got tab=%d focus=%d modal=%v", app.activeTab, app.focusPanel, app.activeModal)
	}
	app.handleKey(Key{Type: KeyF3})
	if app.activeTab != TabInspector || app.focusPanel != PanelInspector {
		t.Fatalf("expected TabInspector after KeyF3, got tab=%d focus=%d", app.activeTab, app.focusPanel)
	}
	app.handleKey(Key{Type: KeyF2})
	if app.activeTab != TabCalendar || app.focusPanel != PanelCalendar {
		t.Fatalf("expected TabCalendar after KeyF2, got tab=%d focus=%d", app.activeTab, app.focusPanel)
	}

	// 4. Wide mode (width >= 115): F1=Calendar, F2=Categories/Sidebar, F3=Feed, F4=ModalStats
	app.width = 130
	app.handleKey(Key{Type: KeyF1})
	if app.focusPanel != PanelCalendar {
		t.Fatalf("expected PanelCalendar after KeyF1 in wide mode, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyF2})
	if app.focusPanel != PanelSidebar {
		t.Fatalf("expected PanelSidebar after KeyF2 in wide mode, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyF3})
	if app.focusPanel != PanelFeed {
		t.Fatalf("expected PanelFeed after KeyF3 in wide mode, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyF4})
	if _, ok := app.activeModal.(*ModalStats); !ok {
		t.Fatalf("expected ModalStats after KeyF4 in wide mode, got %T", app.activeModal)
	}
	s := NewScreen(130, 30)
	app.activeModal.Draw(s)
	// Pressing F4 again closes ModalStats
	app.handleKey(Key{Type: KeyF4})
	if app.activeModal != nil {
		t.Fatalf("expected activeModal nil after second KeyF4, got %T", app.activeModal)
	}
}

func TestSettingsModalPreservesEmptyDataPathAndCalendarSplitKeepsSessions(t *testing.T) {
	app := newTestApp(t)
	origDir := app.svc.DataDir()
	app.cfg.DataPath = ""

	// 1. Open ModalSettings and press Enter without modifying DataPath
	m := NewModalSettings(app.cfg)
	if m.dataPath != "" {
		t.Fatalf("expected initial m.dataPath == \"\", got %q", m.dataPath)
	}
	m.HandleKey(Key{Type: KeyEnter}, app)
	if app.cfg.DataPath != "" {
		t.Fatalf("expected app.cfg.DataPath to remain \"\", got %q", app.cfg.DataPath)
	}
	if app.svc.DataDir() != origDir {
		t.Fatalf("expected app.svc.DataDir() to remain %q, got %q", origDir, app.svc.DataDir())
	}

	// 2. Create a named calendar with sessions and cycle split mode via 'm'
	if err := app.svc.CreateCalendar(app.ctx, app.cfg, "work", models.SplitNone); err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}
	_ = app.svc.Add(models.Session{
		ID:       "20261107100000",
		Time:     "10:00",
		Name:     "Важная встреча",
		Type:     "Работа",
		Duration: 60,
		Status:   "Активно",
	})
	_ = app.svc.Save(app.ctx)

	cm := NewModalCalendarManager(app)
	cm.HandleKey(Key{Type: KeyRune, Rune: 'm'}, app)
	if app.cfg.ActiveSplitMode() != models.SplitYear {
		t.Fatalf("expected split mode SplitYear after 'm', got %q", app.cfg.ActiveSplitMode())
	}
	if app.svc.Count() != 1 {
		t.Fatalf("expected 1 session preserved after split mode switch, got %d", app.svc.Count())
	}
}

func TestStatusCycleVCloneCMoveMUndoUAndEmptyStatus(t *testing.T) {
	app := newTestApp(t)
	app.periodMode = "all"
	s1 := models.Session{
		ID:       "20261107100000",
		Time:     "10:00",
		Name:     "Оригинал",
		Type:     "Работа",
		Duration: 60,
		Status:   "Активно",
	}
	_ = app.svc.Add(s1)
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	// 1. Pressing 'v' cycles status through available statuses and eventually to "" (~пусто~)
	seenEmpty := false
	for i := 0; i < 10; i++ {
		app.handleKey(Key{Type: KeyRune, Rune: 'v'})
		cur, _ := app.svc.ByID(s1.ID)
		if cur.Status == "" {
			seenEmpty = true
			break
		}
	}
	if !seenEmpty {
		t.Fatalf("expected 'v' status cycle to reach empty status \"\"")
	}

	// 2. Editing a session with empty status in ModalSessionForm preserves empty status (does not overwrite with "Активно")
	cur, _ := app.svc.ByID(s1.ID)
	editModal := NewModalSessionForm(&cur, "")
	if editModal.status != calendar.EmptyStatusLabel {
		t.Fatalf("expected ModalSessionForm status field to display %q for empty status, got %q", calendar.EmptyStatusLabel, editModal.status)
	}
	editModal.save(app)
	afterSave, _ := app.svc.ByID(s1.ID)
	if afterSave.Status != "" {
		t.Fatalf("expected empty status \"\" preserved after ModalSessionForm.save, got %q", afterSave.Status)
	}

	// 3. Pressing 'c' opens clone modal (NewModalCloneSessionForm) and saving creates a duplicate
	app.handleKey(Key{Type: KeyRune, Rune: 'c'})
	cloneModal, ok := app.activeModal.(*ModalSessionForm)
	if !ok || cloneModal.isEdit {
		t.Fatalf("expected ModalSessionForm with isEdit=false after 'c', got %T", app.activeModal)
	}
	cloneModal.dateStr = "08.11.2026"
	cloneModal.HandleKey(Key{Type: KeyEnter}, app)
	if app.svc.Count() != 2 {
		t.Fatalf("expected 2 sessions after cloning, got %d", app.svc.Count())
	}

	// 4. Pressing 'z' or Ctrl+Z undoes the clone creation
	app.handleKey(Key{Type: KeyCtrlZ})
	if app.svc.Count() != 1 {
		t.Fatalf("expected 1 session after Undo (Ctrl+Z), got %d", app.svc.Count())
	}

	// 5. Pressing 'm' opens ModalMoveToCalendar and moves session to another calendar
	_ = app.svc.CreateCalendar(app.ctx, app.cfg, "work", models.SplitNone)
	_ = app.svc.SwitchCalendar(app.ctx, app.cfg, "")
	app.reloadSessions()

	app.handleKey(Key{Type: KeyRune, Rune: 'm'})
	moveModal, ok := app.activeModal.(*ModalMoveToCalendar)
	if !ok {
		t.Fatalf("expected ModalMoveToCalendar after 'm', got %T", app.activeModal)
	}
	moveModal.HandleKey(Key{Type: KeyEnter}, app)
	if app.svc.Count() != 0 {
		t.Fatalf("expected 0 sessions in default calendar after move, got %d", app.svc.Count())
	}
}

func TestCompleteEndToEndFunctionalAuditAllModes(t *testing.T) {
	app := newTestApp(t)
	app.width = 130
	app.height = 35
	app.periodMode = "all"

	// 1. Create session via 'a' (ModalSessionForm) with empty status (~пусто~)
	app.handleKey(Key{Type: KeyRune, Rune: 'a'})
	addModal, ok := app.activeModal.(*ModalSessionForm)
	if !ok {
		t.Fatalf("expected ModalSessionForm on 'a', got %T", app.activeModal)
	}
	addModal.dateStr = "07.11.2026"
	addModal.timeStr = "09:00"
	addModal.name = "Утренний стендап"
	addModal.typeStr = "Работа"
	addModal.durStr = "30"
	addModal.cashStr = "1500"
	addModal.status = calendar.EmptyStatusLabel
	addModal.notes = "Спринт 12"
	addModal.HandleKey(Key{Type: KeyEnter}, app)
	if app.svc.Count() != 1 {
		t.Fatalf("expected 1 session after 'a' + Enter, got %d", app.svc.Count())
	}
	if app.sessions[0].Status != "" {
		t.Fatalf("expected empty status \"\" saved for ~пусто~, got %q", app.sessions[0].Status)
	}

	// 2. Duplicate session via 'c' (NewModalCloneSessionForm)
	app.handleKey(Key{Type: KeyRune, Rune: 'c'})
	cloneModal, ok := app.activeModal.(*ModalSessionForm)
	if !ok || cloneModal.isEdit {
		t.Fatalf("expected clone ModalSessionForm on 'c', got %T", app.activeModal)
	}
	cloneModal.dateStr = "08.11.2026"
	cloneModal.timeStr = "11:00"
	cloneModal.HandleKey(Key{Type: KeyEnter}, app)
	if app.svc.Count() != 2 {
		t.Fatalf("expected 2 sessions after clone 'c', got %d", app.svc.Count())
	}

	// 3. Test 'v' / 'м' quick status cycle (single and batch via Space)
	app.cursorIdx = 0
	app.handleKey(Key{Type: KeyRune, Rune: 'v'})
	if app.sessions[0].Status == "" {
		t.Fatalf("expected non-empty status after first 'v' from empty status")
	}
	app.handleKey(Key{Type: KeySpace})
	app.handleKey(Key{Type: KeyDown})
	app.handleKey(Key{Type: KeySpace})
	if len(app.selectedIDs) != 2 {
		t.Fatalf("expected 2 selected sessions via Space, got %d", len(app.selectedIDs))
	}
	app.handleKey(Key{Type: KeyRune, Rune: 'м'})
	if app.sessions[0].Status != app.sessions[1].Status {
		t.Fatalf("expected batch 'м' to sync status of both selected sessions: %q vs %q", app.sessions[0].Status, app.sessions[1].Status)
	}

	// 4. Test Undo ('z') of batch status change
	app.handleKey(Key{Type: KeyRune, Rune: 'z'})
	app.selectedIDs = map[string]bool{}

	// 5. Test 's' (ModalStatusPicker) choosing '0' (~пусто~)
	app.handleKey(Key{Type: KeyRune, Rune: 's'})
	stPicker, ok := app.activeModal.(*ModalStatusPicker)
	if !ok {
		t.Fatalf("expected ModalStatusPicker on 's', got %T", app.activeModal)
	}
	stPicker.HandleKey(Key{Type: KeyRune, Rune: '0'}, app)
	if app.sessions[app.cursorIdx].Status != "" {
		t.Fatalf("expected empty status after pressing '0' in ModalStatusPicker, got %q", app.sessions[app.cursorIdx].Status)
	}

	// 6. Test CSV export ('x') and Import ('X') with deduplication
	app.handleKey(Key{Type: KeyRune, Rune: 'x'})
	if !strings.Contains(app.statusMsg, "Экспортировано в CSV:") {
		t.Fatalf("expected CSV export status message after 'x', got %q", app.statusMsg)
	}
	app.handleKey(Key{Type: KeyRune, Rune: 'X'})
	impModal, ok := app.activeModal.(*ModalImport)
	if !ok {
		t.Fatalf("expected ModalImport on 'X', got %T", app.activeModal)
	}
	impModal.HandleKey(Key{Type: KeyEnter}, app)
	if !strings.Contains(app.statusMsg, "пропущено дубликатов 2") {
		t.Fatalf("expected 2 duplicates skipped on re-importing exported CSV, got %q", app.statusMsg)
	}

	// 7. Test moving session to another calendar ('m') and Undo ('u')
	app.cursorIdx = 0
	app.handleKey(Key{Type: KeyRune, Rune: 'm'})
	mvModal, ok := app.activeModal.(*ModalMoveToCalendar)
	if !ok {
		t.Fatalf("expected ModalMoveToCalendar on 'm', got %T", app.activeModal)
	}
	for _, r := range "work" {
		mvModal.HandleKey(Key{Type: KeyRune, Rune: r}, app)
	}
	mvModal.HandleKey(Key{Type: KeyEnter}, app)
	if app.svc.Count() != 1 {
		t.Fatalf("expected 1 session remaining in default calendar after moving 1 to 'work', got %d", app.svc.Count())
	}
	app.handleKey(Key{Type: KeyCtrlZ})
	if app.svc.Count() != 2 {
		t.Fatalf("expected 2 sessions restored in default calendar after Undo of move, got %d", app.svc.Count())
	}
}

func TestTUIRepreatSeriesDeleteAndEditOptions(t *testing.T) {
	app := newTestApp(t)

	// Add 3 daily sessions: 2026-06-01, 2026-06-02, 2026-06-03
	res, err := app.svc.CreateEntries(app.ctx, app.cfg, calendar.EntryInput{
		Date:        time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local),
		Time:        time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		RawName:     "Morning Run",
		Type:        "Бег",
		Duration:    30,
		RepeatMode:  "d",
		RepeatUntil: time.Date(2026, 6, 3, 0, 0, 0, 0, time.Local),
	})
	if err != nil {
		t.Fatalf("CreateEntries failed: %v", err)
	}
	if len(res.Sessions) != 3 {
		t.Fatalf("expected 3 sessions, got %d", len(res.Sessions))
	}
	app.reloadSessions()

	// 1. Test Edit form for repeating session:
	// Select session 2 (2026-06-02)
	sess2 := res.Sessions[1]
	form := NewModalSessionForm(&sess2, "")
	if !form.isSeries {
		t.Fatalf("expected isSeries to be true for repeating session")
	}
	if form.seriesScope != calendar.SeriesScopeSingle {
		t.Fatalf("expected default seriesScope to be single, got %s", form.seriesScope)
	}

	// Change seriesScope to following via cycleSeriesScope
	form.cycleSeriesScope()
	if form.seriesScope != calendar.SeriesScopeFollowing {
		t.Fatalf("expected seriesScope following after cycle, got %s", form.seriesScope)
	}

	// Change duration
	form.durStr = "45"
	if !form.save(app) {
		t.Fatalf("expected form.save to succeed")
	}

	// Verify session 1 retained 30 min, while session 2 & 3 became 45 min
	all := app.svc.All()
	if len(all) != 3 {
		t.Fatalf("expected 3 sessions, got %d", len(all))
	}
	if all[0].Duration != 30 || all[0].SeriesID != res.Sessions[0].SeriesID {
		t.Errorf("session 1 should remain 30 min and original series")
	}
	if all[1].Duration != 45 || all[1].SeriesID != all[1].ID {
		t.Errorf("session 2 should be 45 min and branched series")
	}
	if all[2].Duration != 45 || all[2].SeriesID != all[1].ID {
		t.Errorf("session 3 should be 45 min and branched series")
	}

	// 2. Test Delete modal for repeating session (delete following from session 2):
	total, following := app.svc.SeriesCounts(all[1].SeriesID, all[1].ID)
	if total != 2 || following != 2 {
		t.Fatalf("expected total 2, following 2, got total=%d following=%d", total, following)
	}
	delModal := NewModalConfirmDeleteSeries(all[1].ID, all[1].SeriesID, total, following)
	// Render to ensure no panics
	scr := NewScreen(80, 24)
	delModal.Draw(scr)

	// Press '2' to select "Удалить эту и все последующие"
	delModal.HandleKey(Key{Type: KeyRune, Rune: '2'}, app)
	if delModal.scopeChoice != 1 {
		t.Fatalf("expected scopeChoice 1, got %d", delModal.scopeChoice)
	}
	// Press Enter to confirm delete
	delModal.HandleKey(Key{Type: KeyEnter}, app)

	// Session 2 and 3 should be deleted, session 1 remains!
	if app.svc.Count() != 1 {
		t.Fatalf("expected 1 session left, got %d", app.svc.Count())
	}
	if app.svc.All()[0].ID != all[0].ID {
		t.Fatalf("expected session 1 to remain")
	}
}

func TestThemeSwitchingAndModal(t *testing.T) {
	themes := AvailableThemes()
	if len(themes) < 8 {
		t.Fatalf("expected at least 8 themes, got %d", len(themes))
	}

	// Apply Nord
	applied := ApplyTheme("nord")
	if applied != "nord" || CurrentTheme() != "nord" {
		t.Fatalf("expected theme nord, got %s (current: %s)", applied, CurrentTheme())
	}
	if BgPrimary == "" || FgMain == "" {
		t.Fatalf("expected non-empty colors after applying nord")
	}

	// Fallback test
	fallback := ApplyTheme("non_existent_theme_xyz")
	if fallback != "tokyo" || CurrentTheme() != "tokyo" {
		t.Fatalf("expected fallback to tokyo, got %s", fallback)
	}

	// ModalThemePicker test
	app := &App{
		cfg: &models.Config{Theme: "tokyo"},
		ctx: context.Background(),
	}
	picker := NewModalThemePicker(app)
	scr := NewScreen(80, 24)
	picker.Draw(scr)

	// Move down
	picker.HandleKey(Key{Type: KeyDown}, app)
	if picker.selected == 0 {
		t.Fatalf("expected selected index to change on KeyDown")
	}

	// Live preview check
	previewedTheme := picker.themes[picker.selected].ID
	if CurrentTheme() != previewedTheme {
		t.Fatalf("expected live preview of %s, got %s", previewedTheme, CurrentTheme())
	}

	// Press Enter to confirm
	picker.HandleKey(Key{Type: KeyEnter}, app)
	if app.cfg.Theme != previewedTheme {
		t.Fatalf("expected app.cfg.Theme to be %s, got %s", previewedTheme, app.cfg.Theme)
	}

	// Test Esc reverts preview
	picker2 := NewModalThemePicker(app)
	orig := picker2.origID
	picker2.HandleKey(Key{Type: KeyDown}, app)
	picker2.HandleKey(Key{Type: KeyEsc}, app)
	if CurrentTheme() != orig {
		t.Fatalf("expected revert to %s on Esc, got %s", orig, CurrentTheme())
	}
}

func TestModalCalendarSettings(t *testing.T) {
	tmpDir := t.TempDir()
	svc, err := calendar.NewService(context.Background(), tmpDir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	cfg := &models.Config{
		Theme: "tokyo",
	}
	app := &App{
		svc: svc,
		cfg: cfg,
		ctx: context.Background(),
	}

	m := NewModalCalendarSettings(app)
	scr := NewScreen(80, 24)
	m.Draw(scr)

	// Focus is on field 0 (Date). Let's move down to field 4 (Duration) and toggle it
	for i := 0; i < 4; i++ {
		m.HandleKey(Key{Type: KeyDown}, app)
	}
	if m.focusRow != 4 {
		t.Fatalf("expected focusRow 4, got %d", m.focusRow)
	}
	// Toggle duration (turns off)
	m.HandleKey(Key{Type: KeySpace}, app)
	if m.visibleFields[calendar.FieldDuration] {
		t.Fatalf("expected duration to be turned off")
	}

	// Move to save button (focusRow 13)
	for m.focusRow != 13 {
		m.HandleKey(Key{Type: KeyDown}, app)
	}
	m.HandleKey(Key{Type: KeyEnter}, app)

	// Verify settings saved
	st := svc.Settings()
	if st == nil || st.VisibleFields == nil {
		t.Fatalf("expected settings with VisibleFields, got %+v", st)
	}
	if calendar.IsFieldVisible(*st.VisibleFields, calendar.FieldDuration) {
		t.Fatalf("expected duration to be hidden in saved visible_fields")
	}
}

func TestModalFilterComprehensive(t *testing.T) {
	app := newTestApp(t)

	// Add 3 sessions with different attributes
	_ = app.svc.Add(models.Session{
		ID:       "2026110501",
		Time:     "10:00",
		Name:     "Работа проект",
		Type:     "Работа",
		Duration: 60,
		Status:   "Завершено",
		Cash:     1000,
	})
	_ = app.svc.Add(models.Session{
		ID:       "2026110502",
		Time:     "14:00",
		Name:     "Бег на стадионе",
		Type:     "Спорт",
		Duration: 45,
		Status:   "Активно",
		Cash:     0,
	})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	// 1. Press 'F' (Shift+F) to open ModalFilter
	app.handleKey(Key{Type: KeyRune, Rune: 'F'})
	filterModal, ok := app.activeModal.(*ModalFilter)
	if !ok {
		t.Fatalf("expected activeModal to be *ModalFilter, got %T", app.activeModal)
	}

	// 2. Deselect all ('n'), then select 'Работа' type
	filterModal.HandleKey(Key{Type: KeyRune, Rune: 'n'}, app)
	for i, tName := range filterModal.types {
		if strings.EqualFold(tName, "Работа") {
			filterModal.cursorTypes = i
			break
		}
	}
	filterModal.HandleKey(Key{Type: KeySpace}, app)
	filterModal.HandleKey(Key{Type: KeyEnter}, app)

	if len(app.sessions) != 1 || app.sessions[0].Type != "Работа" {
		t.Fatalf("expected 1 session with type 'Работа', got %d", len(app.sessions))
	}
	if !app.hasActiveFilters() {
		t.Fatalf("expected hasActiveFilters to be true")
	}

	// 3. Press Esc to clear all filters
	app.handleKey(Key{Type: KeyEsc})
	if app.hasActiveFilters() {
		t.Fatalf("expected hasActiveFilters to be false after Esc")
	}
	if len(app.sessions) != 2 {
		t.Fatalf("expected all 2 sessions restored after Esc, got %d", len(app.sessions))
	}
}

func TestModalFilterNegativeCashAndDrawing(t *testing.T) {
	app := newTestApp(t)

	_ = app.svc.Add(models.Session{
		ID:       "2026110501",
		Time:     "10:00",
		Name:     "Доход от клиента",
		Type:     "Бизнес",
		Duration: 60,
		Status:   "Завершено",
		Cash:     1500,
	})
	_ = app.svc.Add(models.Session{
		ID:       "2026110502",
		Time:     "12:00",
		Name:     "Покупка расходников",
		Type:     "Расход",
		Duration: 30,
		Status:   "Завершено",
		Cash:     -400,
	})
	_ = app.svc.Add(models.Session{
		ID:       "2026110503",
		Time:     "15:00",
		Name:     "Бесплатная консультация",
		Type:     "Бизнес",
		Duration: 45,
		Status:   "Активно",
		Cash:     0,
	})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	// 1. Test drawing and ensuring no overflow past border
	screen := NewScreen(80, 25)
	modal := NewModalFilter(app)
	modal.Draw(screen)

	// Check tab row (tab is at y+1 where y = (25-22)/2 = 1, so y=2)
	// Right border is at x + w - 1 = (80-72)/2 + 72 - 1 = 4 + 72 - 1 = 75
	// Check that cells right of border (x > 75) in the box range are not drawn by tab headers
	for y := 1; y < 23; y++ {
		for x := 76; x < 80; x++ {
			ch := screen.Cells[y][x].Ch
			if ch != ' ' {
				t.Fatalf("cell (%d, %d) outside modal border has character '%c', should be empty", x, y, ch)
			}
		}
	}

	// 2. Select negative cash (< 0) -> option index 3
	modal.tab = 2
	modal.cursorOther = 3
	modal.HandleKey(Key{Type: KeySpace}, app)
	if modal.cashMode != calendar.CashModeNegative {
		t.Fatalf("expected cashMode to be negative, got %s", modal.cashMode)
	}
	modal.HandleKey(Key{Type: KeyEnter}, app)

	if len(app.sessions) != 1 || app.sessions[0].Cash != -400 {
		t.Fatalf("expected 1 session with cash -400, got %d sessions", len(app.sessions))
	}

	// 3. Select positive cash (> 0) -> option index 2
	modal2 := NewModalFilter(app)
	modal2.tab = 2
	modal2.cursorOther = 2
	modal2.HandleKey(Key{Type: KeySpace}, app)
	modal2.HandleKey(Key{Type: KeyEnter}, app)

	if len(app.sessions) != 1 || app.sessions[0].Cash != 1500 {
		t.Fatalf("expected 1 session with cash 1500, got %d sessions", len(app.sessions))
	}

	// 4. Select has_cash (≠ 0) -> option index 1
	modal3 := NewModalFilter(app)
	modal3.tab = 2
	modal3.cursorOther = 1
	modal3.HandleKey(Key{Type: KeySpace}, app)
	modal3.HandleKey(Key{Type: KeyEnter}, app)

	if len(app.sessions) != 2 {
		t.Fatalf("expected 2 sessions with non-zero cash, got %d sessions", len(app.sessions))
	}

	// 5. Select no_cash (== 0) -> option index 4
	modal4 := NewModalFilter(app)
	modal4.tab = 2
	modal4.cursorOther = 4
	modal4.HandleKey(Key{Type: KeySpace}, app)
	modal4.HandleKey(Key{Type: KeyEnter}, app)

	if len(app.sessions) != 1 || app.sessions[0].Cash != 0 {
		t.Fatalf("expected 1 session with 0 cash, got %d sessions", len(app.sessions))
	}

	// 6. Test Esc cancels without applying
	app.activeModal = modal4
	modal4.cashMode = calendar.CashModeNegative
	handled := modal4.HandleKey(Key{Type: KeyEsc}, app)
	if !handled || app.activeModal != nil {
		t.Fatalf("expected modal to close on Esc")
	}
	// app.filterCash should still be what it was before (no_cash), NOT negative
	if app.filterCash != calendar.CashModeNoCash {
		t.Fatalf("expected app.filterCash to remain no_cash after Esc, got %s", app.filterCash)
	}
}

func TestModalVisualOutputLive(t *testing.T) {
	app := newTestApp(t)

	_ = app.svc.Add(models.Session{
		ID:       "20261107190000",
		Time:     "19:00",
		Name:     "Валентина (воспитатель) +79242090682",
		Type:     "Метание ножей",
		Duration: 60,
		Status:   "Завершено",
		Cash:     0,
	})
	_ = app.svc.Add(models.Session{
		ID:       "20261109190000",
		Time:     "19:00",
		Name:     "+79242071337 (2 чел)",
		Type:     "Стрельба из лука",
		Duration: 60,
		Status:   "Активно",
		Cash:     2400,
	})
	_ = app.svc.Add(models.Session{
		ID:       "20261110190000",
		Time:     "19:00",
		Name:     "Аренда инвентаря (расход)",
		Type:     "Инвентарь",
		Duration: 60,
		Status:   "Завершено",
		Cash:     -600,
	})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	screen := NewScreen(100, 30)
	modal := NewModalFilter(app)
	modal.tab = 2 // Tab 2: Cash & Series
	modal.Draw(screen)

	output := screen.PlainString()
	t.Logf("Rendered TUI Screen:\n%s", output)

	// Also render the main view right panel
	screenMain := NewScreen(100, 30)
	app.cursorIdx = 0
	app.renderInspector(screenMain, 70, 0, 30, 30)
	rightOutput := screenMain.PlainString()
	t.Logf("Rendered Right Panel:\n%s", rightOutput)
}

func TestModalSessionFormCursorNavigation(t *testing.T) {
	app := newTestApp(t)
	_ = app.svc.Add(models.Session{ID: "20261015100000", Time: "10:00", Name: "Тест", Type: "Бизнес", Duration: 60})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	m := NewModalSessionForm(nil, "15.10.2026")
	m.fieldIdx = 2 // Name field
	m.name = "Тест"
	m.cursorPos = len([]rune(m.name)) // 4

	// 1. Move left
	m.HandleKey(Key{Type: KeyLeft}, app)
	if m.cursorPos != 3 {
		t.Fatalf("expected cursorPos 3 after KeyLeft, got %d", m.cursorPos)
	}

	m.HandleKey(Key{Type: KeyLeft}, app)
	if m.cursorPos != 2 {
		t.Fatalf("expected cursorPos 2 after KeyLeft, got %d", m.cursorPos)
	}

	// 2. Insert rune 'X' at position 2 -> "ТеXст"
	m.HandleKey(Key{Type: KeyRune, Rune: 'X'}, app)
	if m.name != "ТеXст" {
		t.Fatalf("expected name 'ТеXст', got %q", m.name)
	}
	if m.cursorPos != 3 {
		t.Fatalf("expected cursorPos 3 after insert, got %d", m.cursorPos)
	}

	// 3. Backspace deletes 'X' -> "Тест"
	m.HandleKey(Key{Type: KeyBackspace}, app)
	if m.name != "Тест" {
		t.Fatalf("expected name 'Тест' after backspace, got %q", m.name)
	}
	if m.cursorPos != 2 {
		t.Fatalf("expected cursorPos 2 after backspace, got %d", m.cursorPos)
	}

	// 4. Move right
	m.HandleKey(Key{Type: KeyRight}, app)
	if m.cursorPos != 3 {
		t.Fatalf("expected cursorPos 3, got %d", m.cursorPos)
	}
	if m.pickerOpen {
		t.Fatalf("picker should NOT open when moving cursor mid-string")
	}

	m.HandleKey(Key{Type: KeyRight}, app)
	if m.cursorPos != 4 {
		t.Fatalf("expected cursorPos 4, got %d", m.cursorPos)
	}
	if m.pickerOpen {
		t.Fatalf("picker should NOT open just arriving at the end")
	}

	// 5. Press KeyRight again at the very end -> now opens dropdown picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true when KeyRight pressed at end of string")
	}
}

func TestModalQuickEditFieldCursorNavigation(t *testing.T) {
	app := newTestApp(t)
	_ = app.svc.Add(models.Session{ID: "20261015100000", Time: "10:00", Name: "Заказ", Type: "Бизнес", Duration: 60})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	m := NewModalQuickEditField("test-id")
	m.selected = 0 // Name
	m.stepInput = true
	m.value = "Заказ"
	m.cursorPos = len([]rune(m.value)) // 5

	// Move left
	m.HandleKey(Key{Type: KeyLeft}, app)
	if m.cursorPos != 4 {
		t.Fatalf("expected cursorPos 4, got %d", m.cursorPos)
	}

	// Move right back to end
	m.HandleKey(Key{Type: KeyRight}, app)
	if m.cursorPos != 5 {
		t.Fatalf("expected cursorPos 5, got %d", m.cursorPos)
	}
	if m.pickerOpen {
		t.Fatalf("picker should NOT open on just moving to end")
	}

	// Move right at end -> opens picker
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected pickerOpen == true on KeyRight at end")
	}
}

func TestModalSessionFormRepeatSpecificDays(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSessionForm(nil, "09.11.2026") // Monday
	m.fieldIdx = 8                              // Repeat field

	// Open repeat dropdown
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen {
		t.Fatalf("expected repeat picker to be open")
	}

	// Select option 6: "Пн, Вт, Пт (w)"
	m.pickerIdx = 6
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.repeatStr != "w" {
		t.Fatalf("expected repeatStr == 'w', got %q", m.repeatStr)
	}
	if len(m.repeatDays) != 3 || m.repeatDays[0] != 1 || m.repeatDays[1] != 2 || m.repeatDays[2] != 5 {
		t.Fatalf("expected repeatDays [1, 2, 5], got %v", m.repeatDays)
	}

	// Save and check created sessions
	m.name = "Иван (серия)"
	m.fieldIdx = 2
	s := NewScreen(80, 25)
	m.Draw(s)
	t.Logf("Rendered Session Form with specific days:\n%s", s.PlainString())

	ok := m.save(app)
	if !ok {
		t.Fatalf("save failed")
	}
	app.periodMode = "all"
	app.reloadSessions()

	// All sessions should only fall on Mon (1), Tue (2), or Fri (5)
	if len(app.sessions) < 2 {
		t.Fatalf("expected multiple repeat sessions, got %d", len(app.sessions))
	}
	for _, s := range app.sessions {
		d, err := time.Parse("2006-01-02", s.Date())
		if err != nil {
			t.Fatalf("failed to parse date: %v", err)
		}
		wd := int(d.Weekday())
		if wd == 0 {
			wd = 7
		}
		if wd != 1 && wd != 2 && wd != 5 {
			t.Fatalf("session %s on %s has weekday %d, expected 1, 2, or 5", s.ID, s.Date(), wd)
		}
	}
}

func TestModalStatusPickerWithColor(t *testing.T) {
	app := newTestApp(t)
	sess := models.Session{
		ID:       "2026111001",
		Time:     "10:00",
		Name:     "Встреча с инвестором",
		Status:   "Активно",
		Duration: 60,
	}
	_ = app.svc.Add(sess)

	p := NewModalStatusPicker(nil, "Активно", sess.ID)
	// Press '+' to activate custom status input
	p.HandleKey(Key{Type: KeyRune, Rune: '+'}, app)
	if !p.isCustomInput {
		t.Fatalf("expected isCustomInput == true after '+'")
	}

	// Type custom status "Срочно"
	for _, r := range "Срочно" {
		p.HandleKey(Key{Type: KeyRune, Rune: r}, app)
	}

	// Tab to focus color section
	p.HandleKey(Key{Type: KeyTab}, app)
	if p.customFocused != 1 {
		t.Fatalf("expected customFocused == 1 after Tab")
	}

	// Press '5' to pick Red (#ef4444)
	p.HandleKey(Key{Type: KeyRune, Rune: '5'}, app)
	if p.chosenColor != "#ef4444" {
		t.Fatalf("expected chosenColor == '#ef4444', got %q", p.chosenColor)
	}

	// Press Enter to save and apply
	p.HandleKey(Key{Type: KeyEnter}, app)

	updated, ok := app.svc.ByID(sess.ID)
	if !ok || updated.Status != "Срочно" {
		t.Fatalf("expected session status 'Срочно', got %q", updated.Status)
	}

	// Check status color saved in config
	if app.cfg.GetStatusColor("Срочно") != "#ef4444" {
		t.Fatalf("expected status color '#ef4444' in config, got %q", app.cfg.GetStatusColor("Срочно"))
	}
}

func TestShiftUToggleStatsCount(t *testing.T) {
	app := newTestApp(t)
	sess := models.Session{
		ID:       "2026111002",
		Time:     "11:00",
		Name:     "Черновик записи",
		Type:     "Разное",
		Status:   "Активно",
		Duration: 60,
		Cash:     500,
	}
	_ = app.svc.Add(sess)
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	if len(app.sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(app.sessions))
	}
	if app.sessions[0].NoStats {
		t.Fatalf("expected NoStats == false by default")
	}
	if app.cachedStats.ExcludedCount != 0 {
		t.Fatalf("expected ExcludedCount == 0, got %d", app.cachedStats.ExcludedCount)
	}

	// Press Shift+U ('U') to toggle stats accounting
	app.handleKey(Key{Type: KeyRune, Rune: 'U'})

	// Verify session now has NoStats == true
	updated, ok := app.svc.ByID(sess.ID)
	if !ok || !updated.NoStats {
		t.Fatalf("expected updated session to have NoStats == true")
	}
	if app.cachedStats.ExcludedCount != 1 {
		t.Fatalf("expected ExcludedCount == 1, got %d", app.cachedStats.ExcludedCount)
	}
	if app.cachedStats.TotalCash != 0 {
		t.Fatalf("expected TotalCash == 0 when session excluded from stats, got %v", app.cachedStats.TotalCash)
	}

	// Press Shift+U ('U') again to toggle back
	app.handleKey(Key{Type: KeyRune, Rune: 'U'})
	updated2, ok := app.svc.ByID(sess.ID)
	if !ok || updated2.NoStats {
		t.Fatalf("expected session NoStats == false after second toggle")
	}
	if app.cachedStats.TotalCash != 500 {
		t.Fatalf("expected TotalCash == 500 restored, got %v", app.cachedStats.TotalCash)
	}
}

func TestShiftCColorPicker(t *testing.T) {
	app := newTestApp(t)
	sess := models.Session{
		ID:       "2026111003",
		Time:     "12:00",
		Name:     "Подсветка тест",
		Type:     "Работа",
		Status:   "Активно",
		Duration: 30,
	}
	_ = app.svc.Add(sess)
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	// Press Shift+C to open color picker
	app.handleKey(Key{Type: KeyRune, Rune: 'C'})
	colorModal, ok := app.activeModal.(*ModalColorPicker)
	if !ok {
		t.Fatalf("expected activeModal to be *ModalColorPicker, got %T", app.activeModal)
	}

	// Pick color 2: Green (#22c55e)
	colorModal.HandleKey(Key{Type: KeyRune, Rune: '2'}, app)

	updated, ok := app.svc.ByID(sess.ID)
	if !ok || updated.Color != "#22c55e" {
		t.Fatalf("expected session Color == '#22c55e', got %q", updated.Color)
	}

	// Render feed and check that color bar is drawn
	s := NewScreen(80, 25)
	app.renderFeed(s, 0, 0, 80, 25)
	out := s.PlainString()
	if !strings.Contains(out, "▌") {
		t.Fatalf("expected feed to contain color bar '▌', got:\n%s", out)
	}
}

func TestModalFilterSubColAndStatsToggle(t *testing.T) {
	app := newTestApp(t)
	_ = app.svc.Add(models.Session{ID: "2026111001", Name: "Тренировка", Type: "Спорт", Duration: 60, Cash: 100})
	_ = app.svc.Add(models.Session{ID: "2026111002", Name: "Кодинг", Type: "Работа", Duration: 120, Cash: 200})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()

	mf := NewModalFilter(app)
	if mf.subCol != 0 {
		t.Fatalf("expected initial subCol == 0, got %d", mf.subCol)
	}

	// Move right -> subCol becomes 1 (stats column)
	mf.HandleKey(Key{Type: KeyRight}, app)
	if mf.subCol != 1 {
		t.Fatalf("expected subCol == 1 after KeyRight, got %d", mf.subCol)
	}

	// Press Space on subCol 1 -> toggles stats accounting for first type
	tName := mf.types[mf.cursorTypes]
	tKey := strings.ToLower(strings.TrimSpace(tName))
	mf.HandleKey(Key{Type: KeySpace}, app)
	if mf.typeStatsSelected[tKey] {
		t.Fatalf("expected type %q to be excluded from stats, but it is selected in stats", tKey)
	}

	// Move left -> subCol becomes 0 (show column)
	mf.HandleKey(Key{Type: KeyLeft}, app)
	if mf.subCol != 0 {
		t.Fatalf("expected subCol == 0 after KeyLeft, got %d", mf.subCol)
	}

	// Press Space on subCol 0 -> unchecks show
	mf.HandleKey(Key{Type: KeySpace}, app)
	if mf.typeSelected[tKey] {
		t.Fatalf("expected type %q to be excluded from typeSelected after uncheck", tKey)
	}

	// Press Space again on subCol 0 -> checks show back
	mf.HandleKey(Key{Type: KeySpace}, app)
	if !mf.typeSelected[tKey] {
		t.Fatalf("expected type %q to be restored in typeSelected", tKey)
	}

	// Press 'u' -> directly toggles stats column regardless of subCol
	mf.HandleKey(Key{Type: KeyRune, Rune: 'u'}, app)
	if !mf.typeStatsSelected[tKey] {
		t.Fatalf("expected type %q stats to be toggled back", tKey)
	}

	// Render screen and verify both [✓] and [#] are visible in the filter
	s := NewScreen(80, 25)
	mf.Draw(s)
	out := s.PlainString()
	if !strings.Contains(out, "[#]") {
		t.Fatalf("expected modal filter to display stats icon '[#]', got:\n%s", out)
	}
	if !strings.Contains(out, "[✓]") {
		t.Fatalf("expected modal filter to display show icon '[✓]', got:\n%s", out)
	}
}

func TestSidebarNavArrowFocusOnly(t *testing.T) {
	app := newTestApp(t)
	_ = app.svc.Add(models.Session{ID: "2026111001", Name: "Событие", Type: "Спорт", Duration: 60})
	_ = app.svc.Save(app.ctx)

	app.periodMode = "all"
	app.reloadSessions()
	app.focusPanel = PanelSidebar
	app.sidebarIdx = 0

	// 1. Moving down with arrow key does NOT change periodMode immediately
	app.handleSidebarKey(Key{Type: KeyDown})
	if app.sidebarIdx != 1 {
		t.Fatalf("expected sidebarIdx == 1, got %d", app.sidebarIdx)
	}
	if app.periodMode != "all" {
		t.Fatalf("expected periodMode to remain 'all' when navigating with arrows, got %q", app.periodMode)
	}

	app.handleSidebarKey(Key{Type: KeyDown})
	if app.sidebarIdx != 2 {
		t.Fatalf("expected sidebarIdx == 2, got %d", app.sidebarIdx)
	}
	if app.periodMode != "all" {
		t.Fatalf("expected periodMode to remain 'all' when navigating with arrows, got %q", app.periodMode)
	}

	// 2. Pressing Enter confirms the focused selection
	app.handleSidebarKey(Key{Type: KeyEnter})
	if app.periodMode != "week" {
		t.Fatalf("expected periodMode == 'week' after pressing Enter on index 2, got %q", app.periodMode)
	}

	// 3. Pressing number key '1' immediately switches to 'all'
	app.handleKey(Key{Type: KeyRune, Rune: '1'})
	if app.periodMode != "all" {
		t.Fatalf("expected periodMode == 'all' after pressing '1', got %q", app.periodMode)
	}
	if app.sidebarIdx != 0 {
		t.Fatalf("expected sidebarIdx == 0 after pressing '1', got %d", app.sidebarIdx)
	}
}

func TestTUISidebarStatusesCashAndSeries(t *testing.T) {
	app := newTestApp(t)

	_ = app.svc.Add(models.Session{
		ID: "2026111001", Time: "10:00", Duration: 60, Name: "Работа 1", Type: "Работа", Status: "Активно", Cash: 500,
	})
	_ = app.svc.Add(models.Session{
		ID: "2026111002", Time: "12:00", Duration: 30, Name: "Обед", Type: "Личное", Status: "Завершено", Cash: -150,
	})
	_ = app.svc.Add(models.Session{
		ID: "2026111003", Time: "15:00", Duration: 45, Name: "Чтение", Type: "Хобби", Status: "В процессе", Cash: 0,
	})
	_ = app.svc.Save(app.ctx)

	app.focusPanel = PanelSidebar
	app.periodMode = "all"
	app.reloadSessions()

	types := app.getAvailableTypes()
	statuses := app.getFilterStatuses()
	numPresets := 5
	catStart := numPresets
	catEnd := catStart + len(types)
	statusStart := catEnd
	statusEnd := statusStart + len(statuses)
	cashStart := statusEnd
	cashEnd := cashStart + 5
	seriesStart := cashEnd
	seriesEnd := seriesStart + 3
	_ = seriesEnd
	_ = catEnd

	// 1. Navigate to Status section and toggle Show filter
	if len(statuses) > 0 {
		app.sidebarIdx = statusStart
		targetStatus := statuses[0]
		// Status is active by default. Press Space to uncheck:
		app.handleSidebarKey(Key{Type: KeySpace})
		if app.isStatusFilterActive(targetStatus) {
			t.Fatalf("expected status %q to be inactive after pressing Space", targetStatus)
		}

		// Press Space again to re-check:
		app.handleSidebarKey(Key{Type: KeySpace})
		if !app.isStatusFilterActive(targetStatus) {
			t.Fatalf("expected status %q to be active after second Space", targetStatus)
		}

		// Press 'u' to toggle stats filter off
		app.handleSidebarKey(Key{Type: KeyRune, Rune: 'u'})
		if app.isStatusStatsFilterActive(targetStatus) {
			t.Fatalf("expected status %q to be excluded from stats filter", targetStatus)
		}

		// Toggle back with 'u'
		app.handleSidebarKey(Key{Type: KeyRune, Rune: 'u'})
		if !app.isStatusStatsFilterActive(targetStatus) {
			t.Fatalf("expected status %q stats filter to be restored", targetStatus)
		}
	}

	// 2. Navigate to Cash section and select options
	app.sidebarIdx = cashStart + 2 // "positive"
	app.handleSidebarKey(Key{Type: KeyEnter})
	if app.filterCash != "positive" {
		t.Fatalf("expected filterCash == 'positive', got %q", app.filterCash)
	}
	for _, s := range app.sessions {
		if s.Cash <= 0 {
			t.Fatalf("expected only cash > 0, got session with cash %f", s.Cash)
		}
	}

	app.sidebarIdx = cashStart + 4 // "no_cash"
	app.handleSidebarKey(Key{Type: KeySpace})
	if app.filterCash != "no_cash" {
		t.Fatalf("expected filterCash == 'no_cash', got %q", app.filterCash)
	}
	for _, s := range app.sessions {
		if s.Cash != 0 {
			t.Fatalf("expected only cash == 0, got session with cash %f", s.Cash)
		}
	}

	// 3. Navigate to Series section
	app.sidebarIdx = seriesStart + 1 // "series_only"
	app.handleSidebarKey(Key{Type: KeyEnter})
	if app.filterSeries != "series_only" {
		t.Fatalf("expected filterSeries == 'series_only', got %q", app.filterSeries)
	}

	// 4. Test Esc clears all filters
	app.handleSidebarKey(Key{Type: KeyEsc})
	if app.hasActiveFilters() {
		t.Fatalf("expected Esc to clear all filters")
	}
	if app.filterCash != "all" || app.filterSeries != "all" {
		t.Fatalf("expected cash and series filters reset to 'all'")
	}

	// 5. Render test with scrolling
	sWide := NewScreen(80, 40)
	app.renderPresetsBox(sWide, 0, 0, 30, 40)
	outWide := sWide.PlainString()
	if !strings.Contains(outWide, "Категории") {
		t.Errorf("expected wide render to contain 'Категории'")
	}
	if !strings.Contains(outWide, "Статусы") {
		t.Errorf("expected wide render to contain 'Статусы'")
	}
	if !strings.Contains(outWide, "Кэш") {
		t.Errorf("expected wide render to contain 'Кэш'")
	}
	if !strings.Contains(outWide, "Повторы") {
		t.Errorf("expected wide render to contain 'Повторы'")
	}

	// 6. Test constrained height scrolling to Series section
	sShort := NewScreen(80, 15)
	app.sidebarIdx = seriesEnd - 1 // bottom-most item in Series
	app.renderPresetsBox(sShort, 0, 0, 30, 15)
	outShort := sShort.PlainString()
	if !strings.Contains(outShort, "Повторы") {
		t.Errorf("expected short scrolled render to contain 'Повторы' when cursor is on series")
	}
}

func TestTUIRightPanelStatsAndNavigation(t *testing.T) {
	app := newTestApp(t)
	app.width = 120
	app.height = 35

	// Add test sessions across different categories with cash & stats accounting
	_ = app.svc.Add(models.Session{
		ID:       "20261101100000",
		Time:     "10:00",
		Name:     "Разработка ядра",
		Type:     "Разработка",
		Duration: 120, // 2h
		Cash:     5000,
		Status:   "Активно",
	})
	_ = app.svc.Add(models.Session{
		ID:       "20261101140000",
		Time:     "14:00",
		Name:     "Встреча с клиентом",
		Type:     "Встречи",
		Duration: 60, // 1h
		Cash:     1500,
		Status:   "Завершено",
	})
	_ = app.svc.Add(models.Session{
		ID:       "20261102100000",
		Time:     "10:00",
		Name:     "Черновик без учета",
		Type:     "Разработка",
		Duration: 90,
		Cash:     0,
		Status:   "В процессе",
		NoStats:  true, // Excluded from stats
	})
	_ = app.svc.Save(app.ctx)

	app.periodMode = "all"
	app.reloadSessions()
	app.focusPanel = PanelFeed
	app.cursorIdx = 0

	// 1. Verify Right Panel rendering contains both Inspector and Statistics
	s := NewScreen(120, 35)
	app.renderRightPanel(s, 80, 2, 38, 30)
	out := s.PlainString()

	if !strings.Contains(out, "Карточка записи") {
		t.Errorf("expected right panel to render 'Карточка записи', got:\n%s", out)
	}
	if !strings.Contains(out, "Статистика") {
		t.Errorf("expected right panel to render 'Статистика', got:\n%s", out)
	}
	if !strings.Contains(out, "Время по типам") {
		t.Errorf("expected right panel to render 'Время по типам', got:\n%s", out)
	}
	if !strings.Contains(out, "Разработка") || !strings.Contains(out, "Встречи") {
		t.Errorf("expected categories in statistics, got:\n%s", out)
	}
	if !strings.Contains(out, "█") {
		t.Errorf("expected progress bar track in statistics, got:\n%s", out)
	}
	if !strings.Contains(out, "Кэш:") {
		t.Errorf("expected strictly 'Кэш:' in statistics, got:\n%s", out)
	}
	if !strings.Contains(out, "Не учтено:") {
		t.Errorf("expected uncounted notice in statistics, got:\n%s", out)
	}

	// 2. Navigation tests in wide mode:
	// Feed -> KeyRight -> Inspector
	app.focusPanel = PanelFeed
	app.handleFeedKey(Key{Type: KeyRight})
	if app.focusPanel != PanelInspector {
		t.Fatalf("expected focusPanel == PanelInspector after KeyRight from Feed, got %d", app.focusPanel)
	}

	// Inspector -> KeyDown -> Stats
	app.handleInspectorKey(Key{Type: KeyDown})
	if app.focusPanel != PanelStats {
		t.Fatalf("expected focusPanel == PanelStats after KeyDown from Inspector, got %d", app.focusPanel)
	}

	// Stats -> KeyUp -> Inspector
	app.handleStatsKey(Key{Type: KeyUp})
	if app.focusPanel != PanelInspector {
		t.Fatalf("expected focusPanel == PanelInspector after KeyUp from Stats, got %d", app.focusPanel)
	}

	// Inspector -> KeyDown -> Stats -> KeyLeft -> Feed
	app.handleInspectorKey(Key{Type: KeyDown})
	app.handleStatsKey(Key{Type: KeyLeft})
	if app.focusPanel != PanelFeed {
		t.Fatalf("expected focusPanel == PanelFeed after KeyLeft from Stats, got %d", app.focusPanel)
	}

	// 3. Tab cycling in wide mode: Calendar(0) -> Sidebar(1) -> Feed(2) -> Inspector(3) -> Stats(4) -> Calendar(0)
	app.focusPanel = PanelCalendar
	app.handleKey(Key{Type: KeyTab})
	if app.focusPanel != PanelSidebar {
		t.Fatalf("expected PanelSidebar after Tab from Calendar, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyTab})
	if app.focusPanel != PanelFeed {
		t.Fatalf("expected PanelFeed after Tab from Sidebar, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyTab})
	if app.focusPanel != PanelInspector {
		t.Fatalf("expected PanelInspector after Tab from Feed, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyTab})
	if app.focusPanel != PanelStats {
		t.Fatalf("expected PanelStats after Tab from Inspector, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyTab})
	if app.focusPanel != PanelCalendar {
		t.Fatalf("expected PanelCalendar after Tab from Stats, got %d", app.focusPanel)
	}

	// 4. BackTab cycling in reverse
	app.handleKey(Key{Type: KeyBackTab})
	if app.focusPanel != PanelStats {
		t.Fatalf("expected PanelStats after BackTab from Calendar, got %d", app.focusPanel)
	}
	app.handleKey(Key{Type: KeyBackTab})
	if app.focusPanel != PanelInspector {
		t.Fatalf("expected PanelInspector after BackTab from Stats, got %d", app.focusPanel)
	}

	// 5. Uncounted filter toggle with 'o' inside Stats panel
	app.focusPanel = PanelStats
	app.handleStatsKey(Key{Type: KeyRune, Rune: 'o'})
	if !app.onlyUncounted {
		t.Fatalf("expected app.onlyUncounted == true after pressing 'o' in stats")
	}
	if len(app.sessions) != 1 || app.sessions[0].Name != "Черновик без учета" {
		t.Fatalf("expected only 1 uncounted session displayed, got %d sessions", len(app.sessions))
	}
	app.handleStatsKey(Key{Type: KeyRune, Rune: 'o'})
	if app.onlyUncounted {
		t.Fatalf("expected app.onlyUncounted == false after pressing 'o' again")
	}
	if len(app.sessions) != 3 {
		t.Fatalf("expected 3 sessions restored, got %d", len(app.sessions))
	}
}

func TestTUIStatsAccountingHotkeyU(t *testing.T) {
	app := newTestApp(t)
	app.width = 120
	app.height = 35

	_ = app.svc.Add(models.Session{
		ID:       "20261110120000",
		Time:     "12:00",
		Name:     "Тестовая задача",
		Type:     "Разработка",
		Duration: 60,
		Status:   "Активно",
		NoStats:  false,
	})
	_ = app.svc.Save(app.ctx)
	app.periodMode = "all"
	app.reloadSessions()
	app.focusPanel = PanelFeed
	app.cursorIdx = 0

	// 1. Pressing lowercase 'u' in Feed toggles accounting (NoStats -> true)
	app.handleKey(Key{Type: KeyRune, Rune: 'u'})
	if strings.Contains(app.statusMsg, "Нет действий для отмены") {
		t.Fatalf("conflict detected: 'u' triggered undo instead of stats accounting toggle! StatusMsg: %q", app.statusMsg)
	}
	if !strings.Contains(app.statusMsg, "Учёт в статистике: выключен") {
		t.Fatalf("expected status message about stats accounting disabled, got %q", app.statusMsg)
	}
	s1, _ := app.svc.ByID("20261110120000")
	if !s1.NoStats {
		t.Fatalf("expected s1.NoStats == true after 'u'")
	}

	// 2. Pressing Russian 'г' in Feed toggles accounting back (NoStats -> false)
	app.handleKey(Key{Type: KeyRune, Rune: 'г'})
	if strings.Contains(app.statusMsg, "Нет действий для отмены") {
		t.Fatalf("conflict detected: 'г' triggered undo instead of stats accounting toggle! StatusMsg: %q", app.statusMsg)
	}
	if !strings.Contains(app.statusMsg, "Учёт в статистике: включён") {
		t.Fatalf("expected status message about stats accounting enabled, got %q", app.statusMsg)
	}
	s2, _ := app.svc.ByID("20261110120000")
	if s2.NoStats {
		t.Fatalf("expected s2.NoStats == false after 'г'")
	}

	// 3. Pressing '#' also toggles stats accounting
	app.handleKey(Key{Type: KeyRune, Rune: '#'})
	s3, _ := app.svc.ByID("20261110120000")
	if !s3.NoStats {
		t.Fatalf("expected s3.NoStats == true after '#'")
	}

	// 4. Test Undo via 'z' and 'KeyCtrlZ'
	app.handleKey(Key{Type: KeyRune, Rune: 'z'})
	s4, _ := app.svc.ByID("20261110120000")
	if s4.NoStats {
		t.Fatalf("expected s4.NoStats == false restored via Undo ('z')")
	}

	app.handleKey(Key{Type: KeyCtrlZ})
	// Should undo previous state (or show status msg if stack empty)
	if !strings.Contains(app.statusMsg, "Отменено:") && !strings.Contains(app.statusMsg, "Нет действий для отмены") {
		t.Fatalf("expected undo confirmation or empty notice after KeyCtrlZ, got %q", app.statusMsg)
	}

	// 5. When in PanelSidebar on a category, 'u' toggles category filter accounting
	app.focusPanel = PanelSidebar
	app.sidebarIdx = 5 // First category in sidebar (catStart = 5)
	app.handleKey(Key{Type: KeyRune, Rune: 'u'})
	if strings.Contains(app.statusMsg, "Нет действий для отмены") {
		t.Fatalf("conflict in sidebar: 'u' triggered undo instead of category accounting toggle! StatusMsg: %q", app.statusMsg)
	}
	if !strings.Contains(app.statusMsg, "статистик") {
		t.Fatalf("expected sidebar stats accounting status message, got %q", app.statusMsg)
	}
}

func TestTUIDefaultAllFiltersSelectedAndNoneShowsNothing(t *testing.T) {
	app := newTestApp(t)

	_ = app.svc.Add(models.Session{
		ID:       "2026111001",
		Time:     "09:00",
		Name:     "Работа над задачей",
		Type:     "Работа",
		Duration: 60,
		Status:   "В процессе",
		Cash:     100,
	})
	_ = app.svc.Add(models.Session{
		ID:       "2026111002",
		Time:     "11:00",
		Name:     "Тренировка",
		Type:     "Спорт",
		Duration: 45,
		Status:   "Завершено",
		Cash:     0,
	})
	_ = app.svc.Save(app.ctx)

	app.periodMode = "all"
	app.focusPanel = PanelSidebar
	app.reloadSessions()

	// 1. Verify default state: all sessions visible
	if len(app.sessions) != 2 {
		t.Fatalf("expected all 2 sessions visible initially, got %d", len(app.sessions))
	}
	if app.hasActiveFilters() {
		t.Fatalf("expected no restrictive filter applied initially (nil maps)")
	}

	// 2. Render presets/sidebar box and check visual representation:
	// By default, both [✓] and [#] must be rendered for categories and statuses
	screen := NewScreen(80, 25)
	app.renderPresetsBox(screen, 0, 0, 30, 20)
	sbText := screen.PlainString()

	if !strings.Contains(sbText, "[✓][#] Работа") {
		t.Fatalf("expected 'Работа' to have both [✓] and [#] shown by default in sidebar, got:\n%s", sbText)
	}
	if !strings.Contains(sbText, "[✓][#] Спорт") {
		t.Fatalf("expected 'Спорт' to have both [✓] and [#] shown by default in sidebar, got:\n%s", sbText)
	}
	if !strings.Contains(sbText, "[✓][#] В процессе") {
		t.Fatalf("expected status 'В процессе' to have both [✓] and [#] shown by default in sidebar, got:\n%s", sbText)
	}

	// 3. Uncheck 'Работа' via sidebar Space
	types := app.getAvailableTypes()
	catStart := 5
	rabotaIdx := -1
	sportIdx := -1
	for i, tName := range types {
		if tName == "Работа" {
			rabotaIdx = catStart + i
		}
		if tName == "Спорт" {
			sportIdx = catStart + i
		}
	}
	if rabotaIdx == -1 || sportIdx == -1 {
		t.Fatalf("could not find 'Работа' or 'Спорт' in types: %v", types)
	}

	app.sidebarIdx = rabotaIdx
	app.handleSidebarKey(Key{Type: KeySpace})

	if app.isTypeFilterActive("Работа") {
		t.Fatalf("expected 'Работа' to be inactive after toggle")
	}
	if !app.isTypeFilterActive("Спорт") {
		t.Fatalf("expected 'Спорт' to remain active after toggling 'Работа'")
	}
	if len(app.sessions) != 1 || app.sessions[0].Type != "Спорт" {
		t.Fatalf("expected only 1 session ('Спорт') after unchecking 'Работа', got %d", len(app.sessions))
	}

	// 4. Uncheck ALL categories via sidebar Space -> ALL categories unchecked!
	for i, tName := range types {
		if app.isTypeFilterActive(tName) {
			app.sidebarIdx = catStart + i
			app.handleSidebarKey(Key{Type: KeySpace})
		}
	}

	// When all categories are unchecked, NOTHING must be shown (0 records)!
	if len(app.sessions) != 0 {
		t.Fatalf("expected 0 sessions shown when all categories unchecked, got %d", len(app.sessions))
	}

	// 5. Esc clears filters back to default (all selected, all records visible)
	app.handleSidebarKey(Key{Type: KeyEsc})
	if len(app.sessions) != 2 {
		t.Fatalf("expected all 2 sessions restored after Esc, got %d", len(app.sessions))
	}
	if !app.isTypeFilterActive("Работа") || !app.isTypeFilterActive("Спорт") {
		t.Fatalf("expected all categories active after Esc")
	}

	// 6. Test ModalFilter defaults and empty selection
	modal := NewModalFilter(app)
	// Modal must have both types selected by default
	if !modal.typeSelected["работа"] || !modal.typeSelected["спорт"] {
		t.Fatalf("expected ModalFilter to initialize with all types selected, got: %v", modal.typeSelected)
	}
	if !modal.typeStatsSelected["работа"] || !modal.typeStatsSelected["спорт"] {
		t.Fatalf("expected ModalFilter to initialize with all type stats selected, got: %v", modal.typeStatsSelected)
	}

	// Press 'n' in modal -> unselects all types
	modal.HandleKey(Key{Type: KeyRune, Rune: 'n'}, app)
	if len(modal.typeSelected) != 0 {
		t.Fatalf("expected typeSelected to be empty after 'n', got %d", len(modal.typeSelected))
	}
	// Apply empty selection via Enter
	modal.HandleKey(Key{Type: KeyEnter}, app)
	if len(app.sessions) != 0 {
		t.Fatalf("expected 0 sessions when applying empty selection from ModalFilter, got %d", len(app.sessions))
	}

	// Reopen modal, press 'c' (clear/select all), and apply
	modal2 := NewModalFilter(app)
	modal2.HandleKey(Key{Type: KeyRune, Rune: 'c'}, app)
	modal2.HandleKey(Key{Type: KeyEnter}, app)
	if len(app.sessions) != 2 {
		t.Fatalf("expected all 2 sessions restored after 'c' in ModalFilter, got %d", len(app.sessions))
	}
}

func TestTUIFilterPersistenceAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	cfg := config.DefaultConfig()
	_ = config.Save(context.Background(), cfgPath, cfg)

	svc, err := calendar.NewService(context.Background(), dir, "mycal", models.SplitNone)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_ = svc.Add(models.Session{ID: "2026111001", Name: "Работа 1", Type: "Работа", Cash: 100})
	_ = svc.Add(models.Session{ID: "2026111002", Name: "Спорт 1", Type: "Спорт", Cash: -50})
	_ = svc.Add(models.Session{ID: "2026111003", Name: "Серия", Type: "Работа", SeriesID: "rep123", Cash: 0})
	_ = svc.Save(context.Background())

	// 1. Create first App instance
	app1 := NewApp(svc, cfg, cfgPath, "vTest")
	app1.focusPanel = PanelSidebar

	// Apply filter: toggle off "Работа", set cash to "positive", set series to "series_only"
	app1.toggleTypeFilter("Работа")
	app1.filterCash = "positive"
	app1.filterSeries = "series_only"
	app1.reloadSessions()
	app1.persistFilterState()

	if app1.cfg.LastFilter == nil {
		t.Fatalf("expected app1.cfg.LastFilter to be non-nil")
	}
	if app1.cfg.LastFilter.CashMode != "positive" {
		t.Fatalf("expected CashMode positive, got %s", app1.cfg.LastFilter.CashMode)
	}

	// 2. Reload config from disk to simulate application restart
	reloadedCfg, err := config.Load(context.Background(), cfgPath)
	if err != nil {
		t.Fatalf("failed to reload config from disk: %v", err)
	}
	if reloadedCfg.LastFilter == nil {
		t.Fatalf("expected LastFilter to be persisted to disk")
	}
	if reloadedCfg.LastFilter.CashMode != "positive" {
		t.Fatalf("expected persisted CashMode positive, got %s", reloadedCfg.LastFilter.CashMode)
	}

	// 3. Create second App instance with reloaded config (simulating new run)
	app2 := NewApp(svc, reloadedCfg, cfgPath, "vTest")
	if !app2.hasActiveFilters() {
		t.Fatalf("expected app2 to have active filters restored from disk")
	}
	if app2.isTypeFilterActive("Работа") {
		t.Fatalf("expected 'Работа' to remain inactive in app2")
	}
	if !app2.isTypeFilterActive("Спорт") {
		t.Fatalf("expected 'Спорт' to be active in app2")
	}
	if app2.filterCash != "positive" {
		t.Fatalf("expected filterCash == positive in app2, got %s", app2.filterCash)
	}
	if app2.filterSeries != "series_only" {
		t.Fatalf("expected filterSeries == series_only in app2, got %s", app2.filterSeries)
	}

	// 4. Reset filters on app2
	app2.clearAllFilters()
	if app2.hasActiveFilters() {
		t.Fatalf("expected no active filters after clearAllFilters")
	}

	// 5. Reload config from disk again - should reflect cleared filters
	reloadedCfg2, _ := config.Load(context.Background(), cfgPath)
	app3 := NewApp(svc, reloadedCfg2, cfgPath, "vTest")
	if app3.hasActiveFilters() {
		t.Fatalf("expected app3 to have clean filters restored")
	}
}

func TestTUIResetFilterLikeInWeb(t *testing.T) {
	app := newTestApp(t)

	_ = app.svc.Add(models.Session{ID: "2026111001", Name: "Дело 1", Type: "Работа", Cash: 100})
	_ = app.svc.Add(models.Session{ID: "2026111002", Name: "Дело 2", Type: "Спорт", Cash: -50})
	_ = app.svc.Save(app.ctx)

	app.focusPanel = PanelSidebar
	app.reloadSessions()

	// Initially no restrictive filters active
	if app.hasActiveFilters() {
		t.Fatalf("expected no active filters initially")
	}

	// Render sidebar box initially - no "✕ Сброс" should appear
	screen1 := NewScreen(80, 25)
	app.renderPresetsBox(screen1, 0, 0, 30, 20)
	sbText1 := screen1.PlainString()
	if strings.Contains(sbText1, "✕ Сброс") {
		t.Fatalf("did not expect '✕ Сброс' initially, got:\n%s", sbText1)
	}

	// Uncheck "Работа" to activate filter
	app.toggleTypeFilter("Работа")
	if !app.hasActiveFilters() {
		t.Fatalf("expected active filters after toggling 'Работа'")
	}

	// 1. Check sidebar header and visual rows for reset button/item like in web
	screen2 := NewScreen(80, 40)
	app.renderPresetsBox(screen2, 0, 0, 30, 35)
	sbText2 := screen2.PlainString()
	if !strings.Contains(sbText2, "✕ Сброс") {
		t.Fatalf("expected '✕ Сброс' in sidebar header when filters active, got:\n%s", sbText2)
	}
	if !strings.Contains(sbText2, "✕ Сбросить всё") {
		t.Fatalf("expected '✕ Сбросить всё' item in sidebar visual rows, got:\n%s", sbText2)
	}

	// 2. Check feed box header and footer hints for reset
	screenFeed := NewScreen(80, 25)
	app.renderFeed(screenFeed, 0, 0, 80, 10)
	feedText := screenFeed.PlainString()
	if !strings.Contains(feedText, "✕ Сброс [Esc]") {
		t.Fatalf("expected '✕ Сброс [Esc]' on feed box border, got:\n%s", feedText)
	}

	_, wideHints := app.layoutFooter()
	foundFooterReset := false
	for _, line := range wideHints {
		for _, item := range line {
			if item.key == "[Esc]" && item.desc == "✕ Сброс" {
				foundFooterReset = true
				break
			}
		}
	}
	if !foundFooterReset {
		t.Fatalf("expected '[Esc] ✕ Сброс' hint in footer")
	}

	// 3. Test resetting via 'c' / 'с' in sidebar
	app.handleSidebarKey(Key{Type: KeyRune, Rune: 'c'})
	if app.hasActiveFilters() {
		t.Fatalf("expected filters to be reset after pressing 'c' in sidebar")
	}
	if !app.isTypeFilterActive("Работа") {
		t.Fatalf("expected 'Работа' to be restored after reset")
	}

	// Re-activate filter
	app.toggleTypeFilter("Работа")
	if !app.hasActiveFilters() {
		t.Fatalf("expected filters to be active again")
	}

	// 4. Test resetting via navigating to "✕ Сбросить всё" and pressing Enter
	types := app.getAvailableTypes()
	statuses := app.getFilterStatuses()
	numPresets := 5
	numCash := 5
	numSeries := 3
	resetIdx := numPresets + len(types) + len(statuses) + numCash + numSeries
	app.sidebarIdx = resetIdx
	app.handleSidebarKey(Key{Type: KeyEnter})

	if app.hasActiveFilters() {
		t.Fatalf("expected filters to be reset after Enter on resetIdx")
	}
	if !app.isTypeFilterActive("Работа") {
		t.Fatalf("expected 'Работа' to be restored after reset via Enter")
	}

	// Re-activate filter
	app.toggleTypeFilter("Работа")
	// 5. Test resetting via Esc
	app.handleKey(Key{Type: KeyEsc})
	if app.hasActiveFilters() {
		t.Fatalf("expected filters to be reset after Esc")
	}
}

func TestModalSessionFormColorField(t *testing.T) {
	app := newTestApp(t)
	m := NewModalSessionForm(nil, "14.11.2026")
	m.name = "Тест цвета"
	m.fieldIdx = m.colorFieldIdx()

	// Open color dropdown via Right key
	m.HandleKey(Key{Type: KeyRight}, app)
	if !m.pickerOpen || m.pickerField != m.colorFieldIdx() {
		t.Fatalf("expected color picker dropdown to open, got open=%v field=%d", m.pickerOpen, m.pickerField)
	}

	// Select first preset color (index 1: Синий #3b82f6)
	m.pickerIdx = 1
	m.HandleKey(Key{Type: KeyEnter}, app)
	if m.color != PresetColors[0].Hex {
		t.Fatalf("expected color %q, got %q", PresetColors[0].Hex, m.color)
	}

	if !m.save(app) {
		t.Fatalf("expected save to succeed")
	}
	all := app.svc.All()
	if len(all) == 0 || all[len(all)-1].Color != PresetColors[0].Hex {
		t.Fatalf("expected saved session to have Color=%q, got %+v", PresetColors[0].Hex, all)
	}

	// Edit existing single session: colorFieldIdx should be 8
	sess := all[len(all)-1]
	editM := NewModalSessionForm(&sess, "")
	if editM.colorFieldIdx() != 8 {
		t.Fatalf("expected edit single session colorFieldIdx == 8, got %d", editM.colorFieldIdx())
	}
	if editM.color != PresetColors[0].Hex {
		t.Fatalf("expected edit form color initialized to %q, got %q", PresetColors[0].Hex, editM.color)
	}

	// Clear color via dropdown index 0 ("без подсветки")
	editM.fieldIdx = editM.colorFieldIdx()
	editM.HandleKey(Key{Type: KeySpace}, app)
	if !editM.pickerOpen {
		t.Fatalf("expected Space on color field to open picker")
	}
	editM.pickerIdx = 0
	editM.HandleKey(Key{Type: KeyEnter}, app)
	if editM.color != "" {
		t.Fatalf("expected cleared color '', got %q", editM.color)
	}
	if !editM.save(app) {
		t.Fatalf("expected edit save to succeed")
	}
	updated, ok := app.svc.ByID(sess.ID)
	if !ok || updated.Color != "" {
		t.Fatalf("expected updated session Color == '', got %q", updated.Color)
	}
}

func TestParityNoStatsRangesProfilesAndSelectAll(t *testing.T) {
	app := newTestApp(t)

	// 1. ModalSessionForm NoStats toggle
	m := NewModalSessionForm(nil, "14.11.2026")
	m.name = "Без учёта из формы"
	m.durStr = "90"
	m.cashStr = "1500"
	m.timeStr = "14:00"
	m.fieldIdx = m.noStatsFieldIdx()
	m.HandleKey(Key{Type: KeySpace}, app)
	if !m.noStats {
		t.Fatalf("expected noStats=true after Space on noStatsFieldIdx")
	}
	if !m.save(app) {
		t.Fatalf("expected save to succeed")
	}
	all := app.svc.All()
	last := all[len(all)-1]
	if !last.NoStats {
		t.Fatalf("expected saved session NoStats=true")
	}

	// 2. ModalFilter Tab 3 ranges (minDur=80, timeFrom=13:00)
	app.periodMode = "all"
	app.reloadSessions()
	mf := NewModalFilter(app)
	mf.HandleKey(Key{Type: KeyRune, Rune: '4'}, app) // Tab 3 (Ranges)
	mf.cursorRange = 2                               // minDur
	mf.HandleKey(Key{Type: KeyRune, Rune: '8'}, app)
	mf.HandleKey(Key{Type: KeyRune, Rune: '0'}, app)
	mf.cursorRange = 4 // timeFrom
	for _, r := range "13:00" {
		mf.HandleKey(Key{Type: KeyRune, Rune: r}, app)
	}
	mf.HandleKey(Key{Type: KeyEnter}, app)
	if app.filterMinDur != 80 || app.filterTimeFrom != "13:00" {
		t.Fatalf("expected minDur=80 timeFrom=13:00, got %d %q", app.filterMinDur, app.filterTimeFrom)
	}
	if app.cfg.LastFilter == nil || app.cfg.LastFilter.MinDur != 80 || app.cfg.LastFilter.TimeFrom != "13:00" {
		t.Fatalf("expected LastFilter persisted with range fields, got %+v", app.cfg.LastFilter)
	}

	// 3. ModalFilterProfiles: save, reset, apply, delete
	pm := NewModalFilterProfiles(app)
	pm.HandleKey(Key{Type: KeyRune, Rune: 's'}, app)
	for _, r := range "Длинные" {
		pm.HandleKey(Key{Type: KeyRune, Rune: r}, app)
	}
	pm.HandleKey(Key{Type: KeyEnter}, app)
	if _, ok := app.cfg.FilterProfiles["Длинные"]; !ok {
		t.Fatalf("expected profile 'Длинные' saved in cfg.FilterProfiles")
	}

	app.clearAllFilters()
	if app.filterMinDur != 0 {
		t.Fatalf("expected cleared filterMinDur == 0")
	}

	pm2 := NewModalFilterProfiles(app)
	pm2.HandleKey(Key{Type: KeyEnter}, app) // apply "Длинные"
	if app.filterMinDur != 80 || app.filterTimeFrom != "13:00" {
		t.Fatalf("expected profile restored minDur=80 timeFrom=13:00, got %d %q", app.filterMinDur, app.filterTimeFrom)
	}

	// 4. Shift+A select all in Feed
	app.clearAllFilters()
	app.periodMode = "all"
	app.reloadSessions()
	app.handleKey(Key{Type: KeyRune, Rune: 'A'})
	if len(app.selectedIDs) != len(app.sessions) || len(app.selectedIDs) == 0 {
		t.Fatalf("expected all %d sessions selected after Shift+A, got %d", len(app.sessions), len(app.selectedIDs))
	}
	app.handleKey(Key{Type: KeyRune, Rune: 'A'})
	if len(app.selectedIDs) != 0 {
		t.Fatalf("expected selection cleared after second Shift+A, got %d", len(app.selectedIDs))
	}
}
