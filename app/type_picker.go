package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"mycalendar/calendar"
	"mycalendar/color"
	"mycalendar/models"
)

// pickItemsMulti prompts the user to select one or more items from allItems using
// an interactive toggle list with checkboxes and an in-place substring filter.
func (a *App) pickItemsMulti(allItems []string, title string, itemKindName string) ([]string, bool) {
	if len(allItems) == 0 {
		fmt.Println(color.Yellow(warnMark + " Нет доступных " + itemKindName + "."))
		custom := a.dialog("Введите название для фильтрации (0 — отмена):", "")
		if isCancel(custom) || a.stdinClosed || custom == "" {
			return nil, false
		}
		return []string{custom}, true
	}

	selected := make(map[string]bool, len(allItems))
	filterText := ""

	for {
		// Compute visible items based on filterText
		q := strings.ToLower(strings.TrimSpace(filterText))
		var visible []string
		for _, it := range allItems {
			if q == "" || strings.Contains(strings.ToLower(it), q) {
				visible = append(visible, it)
			}
		}

		fmt.Println()
		fmt.Println(color.Yellow(hdrSep + " " + title + " " + hdrSep))

		if len(visible) == 0 {
			fmt.Println(color.Yellow("  (нет совпадений по запросу: \"" + filterText + "\")"))
		} else {
			for i, it := range visible {
				box := color.Yellow("[ ]")
				if selected[it] {
					box = color.Green("[✓]")
				}
				fmt.Printf("  %s %2d. %s\n", box, i+1, it)
			}
		}
		fmt.Println("  " + strings.Repeat("─", 44))

		selCount := 0
		for _, it := range allItems {
			if selected[it] {
				selCount++
			}
		}

		if filterText != "" {
			fmt.Println(color.Cyan(fmt.Sprintf("  Поиск: \"%s\" (найдено %d из %d, выбрано: %d)  ['*' — сбросить поиск]",
				filterText, len(visible), len(allItems), selCount)))
		} else {
			fmt.Printf("  Выбрано %s: %d из %d\n", itemKindName, selCount, len(allItems))
		}

		if a.cfg.ShowHints {
			fmt.Println(color.Cyan("  → '1', '1, 3' переключить галочки; поиск по тексту; '+' все; '-' снять; Enter готово"))
		}
		a.printPrompt("Номер(а) — переключить [✓]  |  текст — поиск  |  '+' — все  |  Enter — готово (0 — отмена) > ")

		in, ok := a.readLine()
		in = strings.TrimSpace(in)
		if !ok || a.stdinClosed || isCancel(in) {
			return nil, false
		}

		// Done / confirm
		if in == "" || match(in, "ok", "done", "готово", "v", "д") {
			if selCount == 0 {
				fmt.Println(color.Yellow(warnMark + " Ни один вариант не выбран. Отметьте номера, '+' для выбора всех, или 0 для отмены."))
				continue
			}
			var res []string
			for _, it := range allItems {
				if selected[it] {
					res = append(res, it)
				}
			}
			return res, true
		}

		// Quick bulk actions
		if match(in, "+", "all", "все") {
			for _, it := range visible {
				selected[it] = true
			}
			continue
		}
		if match(in, "-", "none", "нет", "снять") {
			for _, it := range visible {
				selected[it] = false
			}
			continue
		}

		// Clear search filter
		if in == "*" || in == "/" || match(in, "clear", "сброс") {
			filterText = ""
			continue
		}

		// Explicit filter syntax: /text
		if strings.HasPrefix(in, "/") {
			filterText = strings.TrimSpace(strings.TrimPrefix(in, "/"))
			if filterText == "*" {
				filterText = ""
			}
			continue
		}

		// Check if input is index selection
		indices, isIndices, err := parseTypeIndices(in, len(visible))
		if isIndices {
			if err != nil {
				fmt.Println(color.Yellow(warnMark + " " + err.Error()))
				continue
			}
			for _, idx := range indices {
				it := visible[idx-1]
				selected[it] = !selected[it]
			}
			continue
		}

		// Otherwise, input contains text/letters: treat as search filter!
		filterText = in
	}
}

// pickTypesMulti prompts the user to select one or more types from allTypes using
// an interactive toggle list with checkboxes and an in-place substring filter.
func (a *App) pickTypesMulti(allTypes []string, title string) ([]string, bool) {
	return a.pickItemsMulti(allTypes, title, "типов")
}

// pickStatusesMulti prompts the user to select one or more statuses from allStatuses using
// an interactive toggle list with checkboxes and an in-place substring filter.
func (a *App) pickStatusesMulti(allStatuses []string, title string) ([]string, bool) {
	return a.pickItemsMulti(allStatuses, title, "статусов")
}

// parseTypeIndices parses toggle strings such as "1", "1, 2", "1 3", "1-3", "1 – 3".
// If the string contains letters, it reports isIndices=false so caller treats it as a search query.
func parseTypeIndices(input string, maxLen int) (indices []int, isIndices bool, err error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return nil, false, nil
	}

	// If there are letters, it's definitely a text search filter
	for _, r := range s {
		if unicode.IsLetter(r) {
			return nil, false, nil
		}
	}

	// Normalize dash characters to ASCII '-'
	s = strings.ReplaceAll(s, "–", "-")
	s = strings.ReplaceAll(s, "—", "-")
	for strings.Contains(s, " -") || strings.Contains(s, "- ") {
		s = strings.ReplaceAll(s, " -", "-")
		s = strings.ReplaceAll(s, "- ", "-")
	}

	// Split by commas and whitespace
	tokens := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	if len(tokens) == 0 {
		return nil, false, nil
	}

	seen := map[int]bool{}
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if strings.Contains(tok, "-") {
			parts := strings.Split(tok, "-")
			if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
				return nil, true, fmt.Errorf("неверный диапазон номеров: %q", tok)
			}
			from, err1 := strconv.Atoi(parts[0])
			to, err2 := strconv.Atoi(parts[1])
			if err1 != nil || err2 != nil {
				return nil, true, fmt.Errorf("неверный диапазон номеров: %q", tok)
			}
			if from > to {
				from, to = to, from
			}
			for i := from; i <= to; i++ {
				if i < 1 || (maxLen > 0 && i > maxLen) {
					return nil, true, fmt.Errorf("номер %d вне диапазона (1–%d)", i, maxLen)
				}
				if !seen[i] {
					seen[i] = true
					indices = append(indices, i)
				}
			}
		} else {
			val, err := strconv.Atoi(tok)
			if err != nil {
				return nil, true, fmt.Errorf("не число: %q", tok)
			}
			if val < 1 || (maxLen > 0 && val > maxLen) {
				return nil, true, fmt.Errorf("номер %d вне диапазона (1–%d)", val, maxLen)
			}
			if !seen[val] {
				seen[val] = true
				indices = append(indices, val)
			}
		}
	}

	return indices, true, nil
}

// filterSessionsByTypes returns only the sessions whose Type matches any of the
// requested types (case-insensitive). If "(без типа)" is requested, sessions with
// empty Type are also included.
func filterSessionsByTypes(sessions []models.Session, types []string) []models.Session {
	if len(types) == 0 {
		return sessions
	}

	matchEmpty := false
	typeSet := make(map[string]bool, len(types))
	for _, t := range types {
		t = strings.TrimSpace(t)
		if t == "(без типа)" || t == "" {
			matchEmpty = true
		} else {
			typeSet[strings.ToLower(t)] = true
		}
	}

	var out []models.Session
	for _, s := range sessions {
		st := strings.TrimSpace(s.Type)
		if st == "" {
			if matchEmpty {
				out = append(out, s)
			}
			continue
		}
		if typeSet[strings.ToLower(st)] {
			out = append(out, s)
		}
	}
	return out
}

// calendarTypes returns all unique types available in the calendar, defaults, and custom types,
// sorted alphabetically. If includeEmpty is true and there are sessions with an empty type,
// "(без типа)" is appended to the list.
func (a *App) calendarTypes(includeEmpty bool) []string {
	out := a.svc.AvailableTypes(a.cfg.CustomTypes, a.cfg.ExcludedTypes)
	if includeEmpty {
		hasEmpty := false
		for _, s := range a.svc.All() {
			if strings.TrimSpace(s.Type) == "" {
				hasEmpty = true
				break
			}
		}
		if hasEmpty {
			out = append(out, calendar.EmptyTypeLabel)
		}
	}
	return out
}

// calendarStatuses returns all unique statuses available in the calendar, defaults, and custom statuses,
// sorted alphabetically. If includeEmpty is true and there are sessions with an empty status,
// "(без статуса)" is appended to the list.
func (a *App) calendarStatuses(includeEmpty bool) []string {
	out := a.svc.AvailableStatuses(a.cfg.CustomStatuses, a.cfg.ExcludedStatuses)
	if includeEmpty {
		hasEmpty := false
		for _, s := range a.svc.All() {
			if strings.TrimSpace(s.Status) == "" {
				hasEmpty = true
				break
			}
		}
		if hasEmpty {
			out = append(out, calendar.EmptyStatusAltLabel)
		}
	}
	return out
}

// existingTypes returns only the types that are actually used in the given sessions.
func (a *App) existingTypes(sessions []models.Session) []string {
	seen := map[string]bool{}
	var out []string
	hasEmpty := false

	for _, s := range sessions {
		t := strings.TrimSpace(s.Type)
		if t == "" {
			hasEmpty = true
			continue
		}
		if !seen[strings.ToLower(t)] {
			seen[strings.ToLower(t)] = true
			out = append(out, t)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})

	if hasEmpty {
		out = append(out, calendar.EmptyTypeLabel)
	}
	return out
}

// existingStatuses returns only the statuses that are actually used in the given sessions.
func (a *App) existingStatuses(sessions []models.Session) []string {
	seen := map[string]bool{}
	var out []string
	hasEmpty := false

	for _, s := range sessions {
		st := strings.TrimSpace(s.Status)
		if st == "" {
			hasEmpty = true
			continue
		}
		if !seen[strings.ToLower(st)] {
			seen[strings.ToLower(st)] = true
			out = append(out, st)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})

	if hasEmpty {
		out = append(out, calendar.EmptyStatusAltLabel)
	}
	return out
}

// formatTypesLabel appends a compact summary of selected types to the base label.
func formatTypesLabel(baseLabel string, types []string) string {
	if len(types) == 0 {
		return baseLabel
	}
	var tag string
	if len(types) == 1 {
		tag = "Тип: " + types[0]
	} else if len(types) <= 3 {
		tag = "Типы: " + strings.Join(types, ", ")
	} else {
		tag = fmt.Sprintf("Выбрано типов: %d", len(types))
	}

	if baseLabel == "" {
		return tag
	}
	return baseLabel + " [" + tag + "]"
}

// extractTypeArg extracts --type, -t, --тип, -т from CLI args.
func extractTypeArg(args []string) (typeVal string, remaining []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--type" || arg == "-t" || arg == "--тип" || arg == "-т" {
			if i+1 < len(args) {
				typeVal = args[i+1]
				i++
				continue
			}
		} else if strings.HasPrefix(arg, "--type=") || strings.HasPrefix(arg, "-t=") ||
			strings.HasPrefix(arg, "--тип=") || strings.HasPrefix(arg, "-т=") {
			parts := strings.SplitN(arg, "=", 2)
			typeVal = parts[1]
			continue
		}
		remaining = append(remaining, arg)
	}
	return strings.TrimSpace(typeVal), remaining
}

// extractStatusArg extracts --status, -s, --статус, -ст from CLI args.
func extractStatusArg(args []string) (statusVal string, remaining []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--status" || arg == "-s" || arg == "--статус" || arg == "-ст" {
			if i+1 < len(args) {
				statusVal = args[i+1]
				i++
				continue
			}
		} else if strings.HasPrefix(arg, "--status=") || strings.HasPrefix(arg, "-s=") ||
			strings.HasPrefix(arg, "--статус=") || strings.HasPrefix(arg, "-ст=") {
			parts := strings.SplitN(arg, "=", 2)
			statusVal = parts[1]
			continue
		}
		remaining = append(remaining, arg)
	}
	return strings.TrimSpace(statusVal), remaining
}

// trimPrefixWord checks if s starts with any of prefixes followed by a delimiter (space, colon, '=').
func trimPrefixWord(s string, prefixes ...string) (string, bool) {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, p := range prefixes {
		pLower := strings.ToLower(p)
		if strings.HasPrefix(lower, pLower) {
			rest := strings.TrimSpace(s)[len(p):]
			if strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, "=") {
				return strings.TrimSpace(rest[1:]), true
			}
		}
	}
	return "", false
}
