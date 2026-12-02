package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"mycalendar/calendar"
	"mycalendar/color"
	"mycalendar/models"
	"mycalendar/parser"
)

// renderList prints a titled, date-grouped list of sessions plus the summary
// and per-type statistics, then runs the interactive detail loop. Every view
// (week/month/period/all/today/CLI) goes through here so the layout and the
// "\edit" / "/filter" affordances stay identical.
func (a *App) renderList(sessions []models.Session, label string) {
	if len(sessions) == 0 {
		fmt.Println()
		fmt.Println(color.Magenta(hdrSep + " " + label + " " + hdrSep))
		fmt.Println(color.Yellow(warnMark + " Записей нет"))
		return
	}
	ordered := append([]models.Session(nil), sessions...)
	sortForDisplay(ordered)

	a.displayList(ordered, label)
	a.detailLoop(ordered, label)
}

// displayList prints the header, date-grouped sessions, summary, and stats.
func (a *App) displayList(ordered []models.Session, label string) {
	fmt.Println()
	fmt.Println(color.Magenta(hdrSep + " " + label + " " + hdrSep))
	a.printSessions(ordered)
	a.printSummary(ordered)
	a.printStats(ordered)
}

// printSessions prints an already display-ordered list, grouped by date, with a
// running row number. The caller sorts once so the numbers printed here and the
// numbers detailLoop accepts cannot drift apart.
func (a *App) printSessions(ordered []models.Session) {
	eff := a.effectiveConfig()
	showTime := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldTime)
	showType := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldType)
	showDur := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldDuration)
	showCash := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldCash)
	showStatus := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldStatus)
	showNotes := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldNotes)

	lastDate := ""
	unit := "min"
	if eff != nil && eff.DurationUnit == "hours" {
		unit = "hours"
	}
	for i, s := range ordered {
		if s.Date() != lastDate {
			lastDate = s.Date()
			fmt.Println(color.Magenta(parser.FormatDate(mustISO(lastDate))))
		}
		var b strings.Builder
		colorBar := " "
		if s.Color != "" {
			colorBar = color.Hex(s.Color, "▌")
		}
		b.WriteString(fmt.Sprintf(" %s%2d.", colorBar, i+1))
		if showTime {
			t := s.Time
			if s.IsRepeat() {
				t = "* " + t
			}
			b.WriteString(fmt.Sprintf(" %-8s", t))
		}
		b.WriteString(fmt.Sprintf(" %-18s", color.Green(s.Name)))
		if showType {
			b.WriteString(fmt.Sprintf(" %-20s", s.Type))
		}
		if showDur {
			durStr := calendar.FormatDuration(s.Duration, unit)
			b.WriteString(fmt.Sprintf(" %-8s", color.Orange(durStr)))
		}
		if showCash && s.Cash != 0 {
			b.WriteString(" Кэш: " + formatCashDetail(s.Cash))
		}
		if showStatus && s.Status != "" {
			b.WriteString(" [" + s.Status + "]")
		}
		if s.NoStats {
			b.WriteString(" " + color.Orange("[⊘]"))
		}
		if showNotes && s.Notes != "" && !showType && !showDur {
			b.WriteString(" — " + s.Notes)
		}
		b.WriteString(" [" + color.Yellow(s.ID) + "]")
		fmt.Println(b.String())
	}
}

func (a *App) printSummary(sessions []models.Session) {
	eff := a.effectiveConfig()
	showDur := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldDuration)
	showCash := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldCash)

	st := calendar.ComputeStats(sessions)
	cashPart := ""
	if showCash && st.TotalCash != 0 {
		cashPart = " | Общий кэш: " + formatCashDetail(st.TotalCash)
	}
	uncPart := ""
	if st.ExcludedCount > 0 {
		uncPart = fmt.Sprintf(" | Не учтено в стат.: %s", color.Yellow(strconv.Itoa(st.ExcludedCount)))
	}
	if showDur {
		fmt.Printf("\nОбщее время: %s | Всего записей: %s%s%s\n",
			color.Orange(fmt.Sprintf("%.1f ч", st.TotalHours)),
			color.Green(strconv.Itoa(st.Count)),
			cashPart,
			uncPart)
	} else {
		fmt.Printf("\nВсего записей: %s%s%s\n",
			color.Green(strconv.Itoa(st.Count)),
			cashPart,
			uncPart)
	}
}

func (a *App) printStats(sessions []models.Session) {
	if len(sessions) == 0 {
		return
	}
	eff := a.effectiveConfig()
	showType := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldType)
	showDur := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldDuration)
	showCash := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldCash)
	showStatus := calendar.IsFieldVisible(eff.VisibleFields, calendar.FieldStatus)

	st := calendar.ComputeStats(sessions)

	fmt.Println()
	fmt.Println(sep)
	fmt.Printf(statFmt+"\n", "Всего записей:", color.Orange(strconv.Itoa(st.Count)))
	if showDur {
		fmt.Printf(statFmt+"\n", "Средняя продолж.:",
			color.Orange(fmt.Sprintf("%.1f мин", st.AvgMinutes)))
	}
	if showCash && st.TotalCash != 0 {
		fmt.Printf(statFmt+"\n", "Общий кэш:", formatCashDetail(st.TotalCash))
	}

	if showType && len(st.ByType) > 0 {
		fmt.Println()
		fmt.Println(color.Yellow("  По типам записей:"))
		for _, ts := range st.ByType {
			name := ts.Type
			if name == "" {
				name = "(без типа)"
			}
			var parts []string
			if showDur {
				parts = append(parts, fmt.Sprintf("%.1f ч (%d мин)", ts.Hours, ts.Minutes))
			} else {
				parts = append(parts, fmt.Sprintf("%d записей", ts.Count))
			}
			if showCash && ts.Cash != 0 {
				parts = append(parts, fmt.Sprintf("Кэш: %s", formatCashDetail(ts.Cash)))
			}
			statStr := color.Orange(strings.Join(parts, " | "))
			fmt.Printf(statFmt+"\n", "    "+name+":", statStr)
		}
		fmt.Println("  " + sep[:36])
	}
	if showStatus && len(st.StatusCounts) > 0 {
		type stRow struct {
			name  string
			count int
		}
		var stRows []stRow
		for name, cnt := range st.StatusCounts {
			if cnt > 0 {
				stRows = append(stRows, stRow{name: name, count: cnt})
			}
		}
		sort.Slice(stRows, func(i, j int) bool {
			if stRows[i].count != stRows[j].count {
				return stRows[i].count > stRows[j].count
			}
			return stRows[i].name < stRows[j].name
		})
		if len(stRows) > 0 {
			fmt.Println()
			fmt.Println(color.Yellow("  По статусам:"))
			for _, sr := range stRows {
				disp := sr.name
				if disp == "" {
					disp = calendar.EmptyStatusAltLabel
				}
				fmt.Printf(statFmt+"\n", "    "+disp+":", color.Cyan(fmt.Sprintf("%d зап.", sr.count)))
			}
			fmt.Println("  " + sep[:36])
		}
	}
	if showDur {
		totalStatStr := color.Orange(fmt.Sprintf("%.1f ч (%d мин)", st.TotalHours, st.TotalMinutes))
		if showCash && st.TotalCash != 0 {
			totalStatStr += fmt.Sprintf(" | Кэш: %s", formatCashDetail(st.TotalCash))
		}
		fmt.Printf(statFmt+"\n", "  Общее время:", totalStatStr)
		fmt.Println(sep)
	}
}

func (a *App) showSessionDetail(s models.Session) {
	fmt.Println()
	fmt.Println(sep)
	eff := a.effectiveConfig()
	unit := "min"
	if eff != nil && eff.DurationUnit == "hours" {
		unit = "hours"
	}
	for _, fSpec := range calendar.SessionFields {
		if fSpec.Key != calendar.FieldID && !calendar.IsFieldVisible(eff.VisibleFields, fSpec.Key) {
			continue
		}
		if fSpec.Key == calendar.FieldSeries {
			if s.IsRepeat() {
				n := len(a.svc.BySeries(s.SeriesID))
				fmt.Printf("  %s%s\n", detailLabel(fSpec.Label+":"), color.Magenta(fmt.Sprintf("повтор, записей в серии: %d", n)))
			}
			continue
		}
		val := fSpec.Format(s, unit)
		switch fSpec.Key {
		case calendar.FieldID:
			val = color.Yellow(val)
		case calendar.FieldDate:
			val = color.Magenta(val)
		case calendar.FieldName:
			val = color.Green(val)
		case calendar.FieldDuration:
			val = color.Orange(val)
		case calendar.FieldCash:
			val = formatCashDetail(s.Cash)
		case calendar.FieldStatus, calendar.FieldNotes:
			val = dash(val)
		}
		fmt.Printf("  %s%s\n", detailLabel(fSpec.Label+":"), val)
	}
	statsLabel := color.Green("Да")
	if s.NoStats {
		statsLabel = color.Red("Исключена из статистики [⊘]")
	}
	fmt.Printf("  %s%s\n", detailLabel("Учёт в стат.:"), statsLabel)
	if s.Color != "" {
		fmt.Printf("  %s%s %s\n", detailLabel("Цвет:"), color.Hex(s.Color, "██"), s.Color)
	}
	fmt.Println(sep)
}

func formatCashDetail(cash float64) string {
	s := calendar.FormatCash(cash)
	if cash < 0 {
		return color.Red(s)
	}
	if cash > 0 {
		return color.Green(s)
	}
	return s
}

// detailLabel pads a field name so every value in the card starts at the same
// column. Padding counts runes, not bytes: "%-19s" would measure the Cyrillic
// labels in UTF-8 bytes and align nothing.
func detailLabel(name string) string {
	const width = 19
	if n := utf8.RuneCountInString(name); n < width {
		return name + strings.Repeat(" ", width-n)
	}
	return name + " "
}

// detailLoop lets the user drill into a listed session by number or ID, edit
// one with a "\" prefix, filter the current list by type with "t" (or "t text"),
// search with "/text", or expand everything with "all". Returns on Enter or closed stdin.
func (a *App) detailLoop(ordered []models.Session, currentLabel ...string) {
	label := "Записи"
	if len(currentLabel) > 0 && currentLabel[0] != "" {
		label = currentLabel[0]
	}

	refreshOrdered := func(prevAll map[string]bool) {
		listed := make(map[string]bool, len(ordered))
		for _, item := range ordered {
			listed[item.ID] = true
		}
		var updated []models.Session
		for _, item := range a.svc.All() {
			if listed[item.ID] || !prevAll[item.ID] {
				updated = append(updated, item)
			}
		}
		ordered = updated
		a.displayList(ordered, label)
	}
	snapshotAllIDs := func() map[string]bool {
		all := a.svc.All()
		ids := make(map[string]bool, len(all))
		for _, item := range all {
			ids[item.ID] = true
		}
		return ids
	}

	for {
		fmt.Println()
		if a.cfg.ShowHints {
			fmt.Println(color.Cyan("  → '1' детали, 'f' фильтр, 't' типы, 'l' сорт., '\\1' правка, 's1' статус, '#1' учёт, 'C1' цвет, 'c1' дубль, 'd1' удал., 'm1' перенос, 'u' отмена"))
		}
		a.printPrompt("№/ID детали | f фильтр | t типы | l сорт. | \\N правка | sN статус | #N учёт | CN цвет | cN дубль | dN удал. | mN перенос | u отмена | Enter назад > ")
		in, ok := a.readLine()
		in = strings.TrimSpace(in)
		if !ok || in == "" {
			return
		}

		// Undo command: "u", "г", "undo"
		if match(in, "u", "г", "undo") {
			prevAll := snapshotAllIDs()
			a.undoCLI()
			refreshOrdered(prevAll)
			continue
		}

		// Sort command: "l", "д", "sort", "сорт"
		if match(in, "l", "д", "sort", "сорт") {
			if a.sortSessionsInteractive(ordered) {
				a.displayList(ordered, label)
			}
			continue
		}

		// Multi-criteria filter command: "f", "а", "фильтр", "filter"
		if match(in, "f", "а", "фильтр", "filter") {
			if a.filterMenuInteractive(ordered, label) {
				a.displayList(ordered, label)
			}
			continue
		}
		if after, ok := trimPrefixWord(in, "f", "а", "фильтр", "filter"); ok {
			crit := calendar.ParseFilterQuery(after)
			matched := calendar.FilterSessions(ordered, crit)
			if len(matched) == 0 {
				fmt.Println(color.Yellow(warnMark + " Ничего не найдено по фильтру: " + after))
			} else {
				a.renderList(matched, label+" ["+crit.Summary()+"]")
				a.displayList(ordered, label)
			}
			continue
		}

		// Direct type filter command: "t", "т", "тип", "type"
		if match(in, "t", "т", "тип", "type") {
			if a.filterByTypesInteractive(ordered, label) {
				a.displayList(ordered, label)
			}
			continue
		}
		if after, ok := trimPrefixWord(in, "t", "т", "тип", "type"); ok {
			if a.filterByTypesDirect(ordered, label, after) {
				a.displayList(ordered, label)
			}
			continue
		}

		if rest, isFilter := strings.CutPrefix(in, "/"); isFilter {
			rest = strings.TrimSpace(rest)
			if rest == "" {
				continue
			}
			if match(rest, "t", "т", "тип", "type") {
				if a.filterByTypesInteractive(ordered, label) {
					a.displayList(ordered, label)
				}
				continue
			}
			if after, ok := trimPrefixWord(rest, "t", "т", "тип", "type"); ok {
				if a.filterByTypesDirect(ordered, label, after) {
					a.displayList(ordered, label)
				}
				continue
			}
			if a.filterAndShow(ordered, label, rest) {
				a.displayList(ordered, label)
			}
			continue
		}
		if match(in, "all", "все", "a") {
			for _, s := range ordered {
				a.showSessionDetail(s)
			}
			continue
		}

		trimmedIn := strings.TrimPrefix(in, "\\")
		isClone := false
		isMove := false
		isColor := false
		isDelete := false
		isNoStats := false
		isStatus := false
		for _, colP := range []string{"color", "цвет", "col", "C", "С"} {
			matchedPrefix := false
			if colP == "C" || colP == "С" {
				matchedPrefix = strings.HasPrefix(trimmedIn, colP)
			} else {
				matchedPrefix = strings.HasPrefix(strings.ToLower(trimmedIn), colP)
			}
			if matchedPrefix && len(trimmedIn) > len(colP) {
				rest := strings.TrimSpace(trimmedIn[len(colP):])
				if _, err := strconv.Atoi(rest); err == nil || len(rest) >= 14 {
					trimmedIn = rest
					isColor = true
					break
				}
			}
		}
		if !isColor {
			actionPrefixes := []struct {
				prefixes []string
				flag     *bool
			}{
				{[]string{"c", "с"}, &isClone},
				{[]string{"m", "ь"}, &isMove},
				{[]string{"del", "d", "в"}, &isDelete},
				{[]string{"#", "u", "г"}, &isNoStats},
				{[]string{"s", "ы", "v", "м"}, &isStatus},
			}
			lowerTrimmed := strings.ToLower(trimmedIn)
			for _, ap := range actionPrefixes {
				matched := false
				for _, p := range ap.prefixes {
					if strings.HasPrefix(lowerTrimmed, p) && len(trimmedIn) > len(p) {
						rest := strings.TrimSpace(trimmedIn[len(p):])
						if _, err := strconv.Atoi(rest); err == nil || len(rest) >= 14 {
							trimmedIn = rest
							*ap.flag = true
							matched = true
							break
						}
					}
				}
				if matched {
					break
				}
			}
		}

		target, edit := trimmedIn, strings.HasPrefix(in, "\\") && !isClone && !isMove && !isColor && !isDelete && !isNoStats && !isStatus
		id := target
		if idx, err := strconv.Atoi(target); err == nil && idx >= 1 && idx <= len(ordered) {
			id = ordered[idx-1].ID
		}
		// Always re-read through the service: the listed slice is a snapshot
		// taken before any edit or delete made from inside this loop.
		s, ok := a.svc.ByID(id)
		if !ok {
			fmt.Println(color.Yellow(warnMark + " Запись не найдена (возможно, уже удалена)"))
			continue
		}
		switch {
		case isColor:
			prevAll := snapshotAllIDs()
			a.setColorCLI(s.ID, "")
			refreshOrdered(prevAll)
		case isNoStats:
			prevAll := snapshotAllIDs()
			a.toggleNoStatsCLI(s.ID)
			refreshOrdered(prevAll)
		case isStatus:
			prevAll := snapshotAllIDs()
			a.setStatusCLI(s.ID)
			refreshOrdered(prevAll)
		case isClone:
			prevAll := snapshotAllIDs()
			a.duplicateSessionCLI(s)
			refreshOrdered(prevAll)
		case isMove:
			prevAll := snapshotAllIDs()
			a.moveSessionCLI(s)
			refreshOrdered(prevAll)
		case isDelete:
			prevAll := snapshotAllIDs()
			a.deleteByID(s.ID)
			refreshOrdered(prevAll)
		case edit:
			prevAll := snapshotAllIDs()
			a.editSession(s.ID)
			refreshOrdered(prevAll)
		default:
			a.showSessionDetail(s)
		}
	}
}

// filterAndShow narrows the sessions currently on screen (not the whole
// calendar) and shows the matches with statistics.
// Returns true if a filtered sub-view was shown and exited, requiring re-display of the parent list.
func (a *App) filterAndShow(sessions []models.Session, currentLabel, query string) bool {
	query = strings.TrimSpace(query)
	if query == "" {
		return false
	}
	crit := calendar.ParseFilterQuery(query)
	matched := calendar.FilterSessions(sessions, crit)
	if len(matched) == 0 {
		fmt.Println(color.Yellow(warnMark + " Ничего не найдено по запросу: " + query))
		return false
	}
	subLabel := currentLabel
	if crit.ActiveCount() > 0 {
		subLabel += " [" + crit.Summary() + "]"
	} else {
		subLabel += " [Поиск: " + query + "]"
	}
	a.renderList(matched, subLabel)
	return true
}

// filterByTypesInteractive prompts for types present in the current view and displays matching sessions.
// Returns true if a sub-view or picker was shown, requiring re-display of the parent list.
func (a *App) filterByTypesInteractive(sessions []models.Session, currentLabel string) bool {
	types := a.existingTypes(sessions)
	if len(types) == 0 {
		fmt.Println(color.Yellow(warnMark + " В текущем списке нет записей с типами."))
		return false
	}
	selected, ok := a.pickTypesMulti(types, "Фильтр текущего списка по типам")
	if !ok || len(selected) == 0 {
		return true
	}
	matched := filterSessionsByTypes(sessions, selected)
	if len(matched) == 0 {
		fmt.Println(color.Yellow(warnMark + " Записей выбранных типов не найдено."))
		return true
	}
	label := formatTypesLabel(currentLabel, selected)
	a.renderList(matched, label)
	return true
}

// filterByTypesDirect filters the current view by types matching query substring.
// Returns true if a filtered sub-view was shown and exited, requiring re-display of the parent list.
func (a *App) filterByTypesDirect(sessions []models.Session, currentLabel, query string) bool {
	query = strings.TrimSpace(query)
	if query == "" {
		return false
	}
	matched := filterSessionsByTypes(sessions, []string{query})
	if len(matched) == 0 {
		fmt.Println(color.Yellow(warnMark + " Нет записей с типом, содержащим: " + query))
		return false
	}
	label := formatTypesLabel(currentLabel, []string{query})
	a.renderList(matched, label)
	return true
}

// pickSession asks the user to choose when a lookup returned several sessions.
func (a *App) pickSession(sessions []models.Session) (models.Session, bool) {
	if len(sessions) == 1 {
		return sessions[0], true
	}
	fmt.Println("\nНайдено несколько записей:")
	unit := "min"
	if a.cfg != nil && a.cfg.DurationUnit == "hours" {
		unit = "hours"
	}
	for i, s := range sessions {
		t := s.Time
		if s.IsRepeat() {
			t = "* " + t
		}
		durStr := calendar.FormatDuration(s.Duration, unit)
		extra := ""
		if s.Cash != 0 {
			extra += " Кэш: " + formatCashDetail(s.Cash)
		}
		if s.Status != "" {
			extra += " [" + s.Status + "]"
		}
		fmt.Printf(listFmt+"\n", i+1, t, color.Green(s.Name), s.Type,
			color.Orange(durStr), extra, color.Yellow(s.ID))
	}
	idx, err := strconv.Atoi(a.prompt(""))
	if err != nil || idx < 1 || idx > len(sessions) {
		fmt.Println(color.Red(errMark + " Некорректный выбор"))
		return models.Session{}, false
	}
	return sessions[idx-1], true
}

func sortForDisplay(sessions []models.Session) {
	sort.SliceStable(sessions, func(i, j int) bool {
		a, b := sessions[i], sessions[j]
		if a.Date() != b.Date() {
			return a.Date() < b.Date()
		}
		if a.Time != b.Time {
			return a.Time < b.Time
		}
		return a.ID < b.ID
	})
}

func mustISO(iso string) time.Time {
	t, _ := time.Parse("2006-01-02", iso)
	return t
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func (a *App) sortSessionsInteractive(ordered []models.Session) bool {
	fmt.Println()
	fmt.Println(color.Yellow(hdrSep + " Сортировка списка " + hdrSep))
	fmt.Println("  1. По дате и времени (по умолчанию)")
	fmt.Println("  2. По наименованию")
	fmt.Println("  3. По типу / категории")
	fmt.Println("  4. По длительности")
	fmt.Println("  5. По кэшу")
	fmt.Println("  6. По статусу")
	fmt.Println("  0. Отмена")
	fieldChoice, ok := a.menuChoice()
	if !ok || match(fieldChoice, "0", "q", "й") {
		return false
	}

	var field string
	switch strings.ToLower(strings.TrimSpace(fieldChoice)) {
	case "1", "date", "дата":
		field = "date"
	case "2", "name", "имя":
		field = "name"
	case "3", "type", "тип":
		field = "type"
	case "4", "duration", "dur", "время":
		field = "duration"
	case "5", "cash", "кэш":
		field = "cash"
	case "6", "status", "статус":
		field = "status"
	default:
		fmt.Println(color.Yellow(warnMark + " Некорректный выбор"))
		return false
	}

	fmt.Println("Направление: 1. По возрастанию (↑)   2. По убыванию (↓)   [Enter = ↑]")
	dirChoice, okDir := a.menuChoice()
	if !okDir {
		return false
	}
	asc := !match(dirChoice, "2", "desc", "d", "убыв")

	sort.SliceStable(ordered, func(i, j int) bool {
		x, y := ordered[i], ordered[j]
		var less bool
		switch field {
		case "name":
			lx, ly := strings.ToLower(x.Name), strings.ToLower(y.Name)
			if lx == ly {
				return x.ID < y.ID
			}
			less = lx < ly
		case "type":
			lx, ly := strings.ToLower(x.Type), strings.ToLower(y.Type)
			if lx == ly {
				return x.ID < y.ID
			}
			less = lx < ly
		case "duration":
			if x.Duration == y.Duration {
				return x.ID < y.ID
			}
			less = x.Duration < y.Duration
		case "cash":
			if x.Cash == y.Cash {
				return x.ID < y.ID
			}
			less = x.Cash < y.Cash
		case "status":
			lx, ly := strings.ToLower(x.Status), strings.ToLower(y.Status)
			if lx == ly {
				return x.ID < y.ID
			}
			less = lx < ly
		default: // date
			if x.Date() != y.Date() {
				less = x.Date() < y.Date()
			} else if x.Time != y.Time {
				less = x.Time < y.Time
			} else {
				less = x.ID < y.ID
			}
		}
		if !asc {
			return !less
		}
		return less
	})
	return true
}
