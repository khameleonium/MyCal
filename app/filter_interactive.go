package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"mycalendar/calendar"
	"mycalendar/color"
	"mycalendar/models"
	"mycalendar/parser"
)

func filterCriteriaFromProfile(p models.FilterProfile, today time.Time) (calendar.FilterCriteria, string) {
	var fc calendar.FilterCriteria
	if len(p.Types) > 0 && !(len(p.Types) == 1 && p.Types[0] == "__all__") {
		fc.Types = append([]string(nil), p.Types...)
	}
	if len(p.StatsTypes) > 0 && !(len(p.StatsTypes) == 1 && p.StatsTypes[0] == "__all__") {
		fc.StatsTypes = append([]string(nil), p.StatsTypes...)
	}
	if len(p.Statuses) > 0 && !(len(p.Statuses) == 1 && p.Statuses[0] == "__all__") {
		fc.Statuses = append([]string(nil), p.Statuses...)
	}
	if len(p.StatsStatuses) > 0 && !(len(p.StatsStatuses) == 1 && p.StatsStatuses[0] == "__all__") {
		fc.StatsStatuses = append([]string(nil), p.StatsStatuses...)
	}
	if p.CashMode != "" && p.CashMode != calendar.CashModeAll {
		fc.CashMode = p.CashMode
	}
	if strings.TrimSpace(p.MinCash) != "" {
		if v, err := calendar.ParseCash(p.MinCash); err == nil {
			fc.MinCash = &v
		}
	}
	if strings.TrimSpace(p.MaxCash) != "" {
		if v, err := calendar.ParseCash(p.MaxCash); err == nil {
			fc.MaxCash = &v
		}
	}
	if p.Series != "" && p.Series != calendar.SeriesModeAll {
		fc.SeriesMode = p.Series
	}
	fc.MinDuration = p.MinDur
	fc.MaxDuration = p.MaxDur
	if len(p.TimeFrom) <= 5 {
		fc.TimeFrom = strings.TrimSpace(p.TimeFrom)
	}
	if len(p.TimeTo) <= 5 {
		fc.TimeTo = strings.TrimSpace(p.TimeTo)
	}
	fc.OnlyUncounted = p.OnlyUncounted
	fc.Query = p.SearchQuery

	periodDesc := "Все даты"
	switch {
	case p.Period == "today":
		d := today.Format("2006-01-02")
		fc.DateFrom, fc.DateTo = d, d
		periodDesc = "Сегодня (" + parser.FormatDate(today) + ")"
	case p.Period == "week":
		mon, sun := calendar.WeekBounds(today)
		fc.DateFrom = mon.Format("2006-01-02")
		fc.DateTo = sun.Format("2006-01-02")
		periodDesc = "Текущая неделя"
	case p.Period == "month":
		first, last := calendar.MonthBounds(today)
		fc.DateFrom = first.Format("2006-01-02")
		fc.DateTo = last.Format("2006-01-02")
		periodDesc = "Текущий месяц"
	case strings.HasPrefix(p.Period, "day:"):
		d := strings.TrimPrefix(p.Period, "day:")
		fc.DateFrom, fc.DateTo = d, d
		periodDesc = d
	case strings.HasPrefix(p.Period, "custom:"):
		parts := strings.Split(strings.TrimPrefix(p.Period, "custom:"), ":")
		if len(parts) == 2 {
			fc.DateFrom, fc.DateTo = parts[0], parts[1]
			periodDesc = parts[0] + " — " + parts[1]
		}
	}
	return fc, periodDesc
}

func filterProfileFromCriteria(name string, fc calendar.FilterCriteria) models.FilterProfile {
	p := models.FilterProfile{
		Name:          name,
		CashMode:      fc.CashMode,
		Series:        fc.SeriesMode,
		MinDur:        fc.MinDuration,
		MaxDur:        fc.MaxDuration,
		TimeFrom:      fc.TimeFrom,
		TimeTo:        fc.TimeTo,
		OnlyUncounted: fc.OnlyUncounted,
		SearchQuery:   fc.Query,
	}
	if len(fc.Types) == 0 {
		p.Types = []string{"__all__"}
	} else {
		p.Types = append([]string(nil), fc.Types...)
	}
	if len(fc.StatsTypes) == 0 {
		p.StatsTypes = []string{"__all__"}
	} else {
		p.StatsTypes = append([]string(nil), fc.StatsTypes...)
	}
	if len(fc.Statuses) == 0 {
		p.Statuses = []string{"__all__"}
	} else {
		p.Statuses = append([]string(nil), fc.Statuses...)
	}
	if len(fc.StatsStatuses) == 0 {
		p.StatsStatuses = []string{"__all__"}
	} else {
		p.StatsStatuses = append([]string(nil), fc.StatsStatuses...)
	}
	if fc.MinCash != nil {
		p.MinCash = strconv.FormatFloat(*fc.MinCash, 'f', -1, 64)
	}
	if fc.MaxCash != nil {
		p.MaxCash = strconv.FormatFloat(*fc.MaxCash, 'f', -1, 64)
	}
	if fc.DateFrom != "" && fc.DateTo != "" {
		p.Period = "custom:" + fc.DateFrom + ":" + fc.DateTo
	}
	return p
}

// filterCLI handles non-interactive or interactive execution of the "filter" subcommand.
func (a *App) filterCLI(args []string) {
	if len(args) == 0 {
		a.filterMenuInteractive(a.svc.All(), "Все записи")
		return
	}
	query := strings.TrimSpace(strings.Join(args, " "))
	if strings.HasPrefix(query, "@") {
		profName := strings.TrimSpace(strings.TrimPrefix(query, "@"))
		if a.cfg == nil || len(a.cfg.FilterProfiles) == 0 {
			fmt.Println(color.Yellow(warnMark + " Сохранённых профилей фильтров нет."))
			return
		}
		var found *models.FilterProfile
		for k, v := range a.cfg.FilterProfiles {
			if strings.EqualFold(k, profName) {
				cp := v
				cp.Name = k
				found = &cp
				break
			}
		}
		if found == nil {
			fmt.Println(color.Red(errMark + " Профиль фильтров не найден: " + profName))
			return
		}
		crit, _ := filterCriteriaFromProfile(*found, a.today())
		matched := calendar.FilterSessions(a.svc.All(), crit)
		a.renderList(matched, "Профиль «"+found.Name+"»")
		return
	}
	crit := calendar.ParseFilterQuery(query)
	matched := calendar.FilterSessions(a.svc.All(), crit)
	label := "Фильтр: " + crit.Summary()
	a.renderList(matched, label)
}

// filterMenuInteractive displays an interactive wizard to configure multi-criteria filters
// and view matching records in real time.
// Returns true if a filtered list was displayed and exited, requiring re-display of caller view.
func (a *App) filterMenuInteractive(baseSessions []models.Session, baseLabel string) bool {
	var fc calendar.FilterCriteria
	periodDesc := "Все даты"

	for {
		matched := calendar.FilterSessions(baseSessions, fc)

		fmt.Println()
		fmt.Println(color.Yellow(hdrSep + " Расширенный фильтр записей " + hdrSep))

		// 1. Period description
		fmt.Printf(" 1. Период:       %s\n", color.Cyan(periodDesc))

		// 2. Types description
		typesDesc := "Все"
		if len(fc.Types) > 0 {
			typesDesc = strings.Join(fc.Types, ", ")
		}
		fmt.Printf(" 2. Типы:         %s\n", color.Cyan(typesDesc))

		// 3. Statuses description
		statusesDesc := "Все"
		if len(fc.Statuses) > 0 {
			statusesDesc = strings.Join(fc.Statuses, ", ")
		}
		fmt.Printf(" 3. Статусы:      %s\n", color.Cyan(statusesDesc))

		// 4. Cash description
		cashDesc := "Все"
		switch fc.CashMode {
		case calendar.CashModeHasCash:
			cashDesc = "С кэшем (≠ 0)"
		case calendar.CashModePositive:
			cashDesc = "Кэш > 0"
		case calendar.CashModeNegative:
			cashDesc = "Кэш < 0"
		case calendar.CashModeNoCash:
			cashDesc = "Без кэша (= 0)"
		default:
			if fc.HasCash != nil {
				if *fc.HasCash {
					cashDesc = "Только с кэшем"
				} else {
					cashDesc = "Только без кэша"
				}
			}
		}
		if fc.MinCash != nil || fc.MaxCash != nil {
			rangePart := ""
			if fc.MinCash != nil && fc.MaxCash != nil {
				rangePart = fmt.Sprintf("от %.0f до %.0f", *fc.MinCash, *fc.MaxCash)
			} else if fc.MinCash != nil {
				rangePart = fmt.Sprintf(">= %.0f", *fc.MinCash)
			} else {
				rangePart = fmt.Sprintf("<= %.0f", *fc.MaxCash)
			}
			if cashDesc == "Все" {
				cashDesc = rangePart
			} else {
				cashDesc += " (" + rangePart + ")"
			}
		}
		fmt.Printf(" 4. Кэш:          %s\n", color.Cyan(cashDesc))

		// 5. Series description
		seriesDesc := "Все"
		if fc.SeriesMode == calendar.SeriesModeSeries {
			seriesDesc = "Только серии"
		} else if fc.SeriesMode == calendar.SeriesModeSingle {
			seriesDesc = "Только одиночные"
		}
		fmt.Printf(" 5. Серии:        %s\n", color.Cyan(seriesDesc))

		// 6. Text query description
		queryDesc := "—"
		if fc.Query != "" {
			queryDesc = `"` + fc.Query + `"`
		}
		fmt.Printf(" 6. Поиск текста: %s\n", color.Cyan(queryDesc))

		// 9. Duration range description
		durDesc := "Любая"
		if fc.MinDuration > 0 && fc.MaxDuration > 0 {
			durDesc = fmt.Sprintf("%d..%d мин", fc.MinDuration, fc.MaxDuration)
		} else if fc.MinDuration > 0 {
			durDesc = fmt.Sprintf("от %d мин", fc.MinDuration)
		} else if fc.MaxDuration > 0 {
			durDesc = fmt.Sprintf("до %d мин", fc.MaxDuration)
		}
		fmt.Printf(" 9. Длительность: %s\n", color.Cyan(durDesc))

		// 10. Time-of-day range description
		timeDesc := "Любое"
		if fc.TimeFrom != "" || fc.TimeTo != "" {
			from := fc.TimeFrom
			if from == "" {
				from = "00:00"
			}
			to := fc.TimeTo
			if to == "" {
				to = "23:59"
			}
			timeDesc = from + " — " + to
		}
		fmt.Printf("10. Время суток:  %s\n", color.Cyan(timeDesc))

		// 11. Only uncounted description
		uncDesc := "Нет (все записи)"
		if fc.OnlyUncounted {
			uncDesc = "Да (только исключённые [⊘])"
		}
		fmt.Printf("11. Неучтённые:   %s\n", color.Cyan(uncDesc))

		profCount := 0
		if a.cfg != nil {
			profCount = len(a.cfg.FilterProfiles)
		}
		fmt.Printf("12. Профили:      %s\n", color.Cyan(fmt.Sprintf("сохранено: %d", profCount)))

		fmt.Println("  " + strings.Repeat("─", 44))
		resCountStr := fmt.Sprintf("[%d записей]", len(matched))
		if len(matched) > 0 {
			resCountStr = color.Green(resCountStr)
		} else {
			resCountStr = color.Yellow(resCountStr)
		}
		fmt.Printf(" Enter / 7. Показать результат %s\n", resCountStr)
		fmt.Println(" c | 8. Сбросить все фильтры")
		fmt.Println(" q | 0. Назад / Отмена")

		choice, ok := a.menuChoice()
		if !ok || match(choice, "0", "q", "й") {
			return false
		}

		switch {
		case choice == "" || match(choice, "7", "v", "м"):
			if len(matched) == 0 {
				fmt.Println(color.Yellow(warnMark + " По выбранным фильтрам записей не найдено."))
				continue
			}
			label := baseLabel
			if !fc.IsEmpty() {
				label = baseLabel + " [" + fc.Summary() + "]"
			}
			a.renderList(matched, label)
			return true

		case match(choice, "1", "p", "з"):
			// Period chooser
			fmt.Println()
			fmt.Println(color.Yellow(hdrSep + " Выбор периода " + hdrSep))
			fmt.Println(" 1. За эту неделю")
			fmt.Println(" 2. За этот месяц")
			fmt.Println(" 3. Указать диапазон дат (например: 01.10-15.10)")
			fmt.Println(" 4. Сбросить (все даты)")
			fmt.Println(" 0. Назад")
			pChoice, pOk := a.menuChoice()
			if !pOk || match(pChoice, "0", "q") {
				continue
			}
			switch {
			case match(pChoice, "1", "w"):
				mon, sun := calendar.WeekBounds(a.today())
				fc.DateFrom = mon.Format("2006-01-02")
				fc.DateTo = sun.Format("2006-01-02")
				periodDesc = "Текущая неделя (" + parser.FormatDate(mon) + " — " + parser.FormatDate(sun) + ")"
			case match(pChoice, "2", "m"):
				first, last := calendar.MonthBounds(a.today())
				fc.DateFrom = first.Format("2006-01-02")
				fc.DateTo = last.Format("2006-01-02")
				periodDesc = "Текущий месяц (" + parser.FormatDate(first) + " — " + parser.FormatDate(last) + ")"
			case match(pChoice, "3", "p"):
				start, end, ok := a.askPeriod("Введите период:", "Примеры: 2026, 12.2025, 10-12, 01.12-15.12; 0 — отмена")
				if ok {
					fc.DateFrom = start.Format("2006-01-02")
					fc.DateTo = end.Format("2006-01-02")
					periodDesc = parser.FormatDate(start) + " — " + parser.FormatDate(end)
				}
			case match(pChoice, "4", "a", "all"):
				fc.DateFrom = ""
				fc.DateTo = ""
				periodDesc = "Все даты"
			}

		case match(choice, "2", "t", "е"):
			// Types multi-picker
			available := a.calendarTypes(true)
			picked, ok := a.pickTypesMulti(available, "Фильтр по типам")
			if ok {
				fc.Types = picked
			}

		case match(choice, "3", "s", "ы"):
			// Statuses multi-picker
			available := a.calendarStatuses(true)
			picked, ok := a.pickStatusesMulti(available, "Фильтр по статусам")
			if ok {
				fc.Statuses = picked
			}

		case match(choice, "4", "cash", "кэш"):
			// Cash chooser
			fmt.Println()
			fmt.Println(color.Yellow(hdrSep + " Фильтр по кэшу " + hdrSep))
			fmt.Println(" 1. Любые (сбросить фильтр)")
			fmt.Println(" 2. С кэшем (≠ 0)")
			fmt.Println(" 3. Кэш > 0")
			fmt.Println(" 4. Кэш < 0")
			fmt.Println(" 5. Без кэша (= 0)")
			fmt.Println(" 6. Указать диапазон (мин / макс)")
			fmt.Println(" 0. Назад")
			cChoice, cOk := a.menuChoice()
			if !cOk || match(cChoice, "0", "q") {
				continue
			}
			switch {
			case match(cChoice, "1", "a", "все"):
				fc.CashMode = ""
				fc.HasCash = nil
				fc.MinCash = nil
				fc.MaxCash = nil
			case match(cChoice, "2"):
				fc.CashMode = calendar.CashModeHasCash
				fc.HasCash = nil
			case match(cChoice, "3", "+"):
				fc.CashMode = calendar.CashModePositive
				fc.HasCash = nil
			case match(cChoice, "4", "-"):
				fc.CashMode = calendar.CashModeNegative
				fc.HasCash = nil
			case match(cChoice, "5"):
				fc.CashMode = calendar.CashModeNoCash
				fc.HasCash = nil
			case match(cChoice, "6"):
				minStr := a.dialog("Минимальный кэш (Enter — без ограничения, 0 — отмена):", "")
				if !isCancel(minStr) {
					if strings.TrimSpace(minStr) == "" {
						fc.MinCash = nil
					} else if n, err := calendar.ParseCash(minStr); err == nil {
						fc.HasCash = nil
						fc.MinCash = &n
					}
					maxStr := a.dialog("Максимальный кэш (Enter — без ограничения, 0 — отмена):", "")
					if !isCancel(maxStr) {
						if strings.TrimSpace(maxStr) == "" {
							fc.MaxCash = nil
						} else if n, err := calendar.ParseCash(maxStr); err == nil {
							fc.HasCash = nil
							fc.MaxCash = &n
						}
					}
				}
			}

		case match(choice, "5", "series", "серии"):
			// Series chooser
			fmt.Println()
			fmt.Println(color.Yellow(hdrSep + " Фильтр по сериям " + hdrSep))
			fmt.Println(" 1. Все записи (одиночные и серии)")
			fmt.Println(" 2. Только серии (повторяющиеся)")
			fmt.Println(" 3. Только одиночные (без повторов)")
			fmt.Println(" 0. Назад")
			sChoice, sOk := a.menuChoice()
			if !sOk || match(sChoice, "0", "q") {
				continue
			}
			switch {
			case match(sChoice, "1", "a"):
				fc.SeriesMode = calendar.SeriesModeAll
			case match(sChoice, "2", "s"):
				fc.SeriesMode = calendar.SeriesModeSeries
			case match(sChoice, "3"):
				fc.SeriesMode = calendar.SeriesModeSingle
			}

		case match(choice, "6", "/"):
			// Query full-text
			q := a.dialog("Поисковый запрос (подстрока, 0 — отмена, Enter — очистить):", fc.Query)
			if isCancel(q) {
				continue
			}
			fc.Query = strings.TrimSpace(q)

		case match(choice, "9", "d", "д", "dur"):
			minStr := a.dialog("Мин. длительность в минутах (Enter — очистить, 0 — отмена):", "")
			if isCancel(minStr) {
				continue
			}
			if strings.TrimSpace(minStr) == "" {
				fc.MinDuration = 0
			} else if n, err := strconv.Atoi(strings.TrimSpace(minStr)); err == nil && n > 0 {
				fc.MinDuration = n
			}
			maxStr := a.dialog("Макс. длительность в минутах (Enter — очистить, 0 — отмена):", "")
			if isCancel(maxStr) {
				continue
			}
			if strings.TrimSpace(maxStr) == "" {
				fc.MaxDuration = 0
			} else if n, err := strconv.Atoi(strings.TrimSpace(maxStr)); err == nil && n > 0 {
				fc.MaxDuration = n
			}

		case match(choice, "10", "h", "time", "время"):
			fromStr := a.dialog("Время суток ОТ (ЧЧ:ММ, Enter — очистить, 0 — отмена):", fc.TimeFrom)
			if isCancel(fromStr) {
				continue
			}
			if strings.TrimSpace(fromStr) == "" {
				fc.TimeFrom = ""
			} else if tm, err := parser.ParseTime(fromStr); err == nil {
				fc.TimeFrom = tm.Format("15:04")
			} else {
				fmt.Println(color.Red(errMark + " Неверный формат времени"))
				continue
			}
			toStr := a.dialog("Время суток ДО (ЧЧ:ММ, Enter — очистить, 0 — отмена):", fc.TimeTo)
			if isCancel(toStr) {
				continue
			}
			if strings.TrimSpace(toStr) == "" {
				fc.TimeTo = ""
			} else if tm, err := parser.ParseTime(toStr); err == nil {
				fc.TimeTo = tm.Format("15:04")
			} else {
				fmt.Println(color.Red(errMark + " Неверный формат времени"))
			}

		case match(choice, "11", "o", "щ", "uncounted"):
			fc.OnlyUncounted = !fc.OnlyUncounted

		case match(choice, "12", "prof", "проф", "profiles"):
			var names []string
			if a.cfg != nil {
				for k := range a.cfg.FilterProfiles {
					names = append(names, k)
				}
				sort.Strings(names)
			}
			fmt.Println()
			fmt.Println(color.Yellow(hdrSep + " Профили фильтров " + hdrSep))
			if len(names) == 0 {
				fmt.Println("  (нет сохранённых профилей)")
			} else {
				for i, n := range names {
					fmt.Printf("  %d. %s\n", i+1, n)
				}
			}
			fmt.Println("  s. Сохранить текущие фильтры как профиль")
			fmt.Println("  d. Удалить профиль")
			fmt.Println("  0. Назад")
			pIn, pOk := a.menuChoice()
			if !pOk || match(pIn, "0", "q") {
				continue
			}
			if match(pIn, "s", "ы", "save") {
				pName := strings.TrimSpace(a.dialog("Название нового профиля (0 — отмена):", ""))
				if pName != "" && !isCancel(pName) {
					if a.cfg.FilterProfiles == nil {
						a.cfg.FilterProfiles = make(map[string]models.FilterProfile)
					}
					a.cfg.FilterProfiles[pName] = filterProfileFromCriteria(pName, fc)
					a.saveConfig()
					fmt.Println(color.Green(okMark + " Профиль фильтров сохранён: " + pName))
				}
			} else if match(pIn, "d", "в", "del") && len(names) > 0 {
				delIn := strings.TrimSpace(a.dialog("Номер профиля для удаления (0 — отмена):", ""))
				if idx, err := strconv.Atoi(delIn); err == nil && idx >= 1 && idx <= len(names) {
					target := names[idx-1]
					delete(a.cfg.FilterProfiles, target)
					a.saveConfig()
					fmt.Println(color.Green(okMark + " Профиль удалён: " + target))
				}
			} else if idx, err := strconv.Atoi(pIn); err == nil && idx >= 1 && idx <= len(names) {
				target := names[idx-1]
				if prof, okP := a.cfg.FilterProfiles[target]; okP {
					fc, periodDesc = filterCriteriaFromProfile(prof, a.today())
					fmt.Println(color.Green(okMark + " Загружен профиль: " + target))
				}
			}

		case match(choice, "8", "c", "с", "reset"):
			// Reset all filters
			fc = calendar.FilterCriteria{}
			periodDesc = "Все даты"
			fmt.Println(color.Green("✓ Все фильтры сброшены"))
		}
	}
}
