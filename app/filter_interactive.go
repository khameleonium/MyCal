package app

import (
	"fmt"
	"strconv"
	"strings"

	"mycalendar/calendar"
	"mycalendar/color"
	"mycalendar/models"
	"mycalendar/parser"
)

// filterCLI handles non-interactive or interactive execution of the "filter" subcommand.
func (a *App) filterCLI(args []string) {
	if len(args) == 0 {
		a.filterMenuInteractive(a.svc.All(), "Все записи")
		return
	}
	query := strings.Join(args, " ")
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
		if fc.HasCash != nil {
			if *fc.HasCash {
				cashDesc = "Только с кэшем"
			} else {
				cashDesc = "Только без кэша"
			}
		} else if fc.MinCash != nil || fc.MaxCash != nil {
			if fc.MinCash != nil && fc.MaxCash != nil {
				cashDesc = fmt.Sprintf("от %.0f до %.0f", *fc.MinCash, *fc.MaxCash)
			} else if fc.MinCash != nil {
				cashDesc = fmt.Sprintf(">= %.0f", *fc.MinCash)
			} else {
				cashDesc = fmt.Sprintf("<= %.0f", *fc.MaxCash)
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
			fmt.Println(" 2. Только с кэшем (> 0)")
			fmt.Println(" 3. Только без кэша (= 0)")
			fmt.Println(" 4. Указать минимальный кэш")
			fmt.Println(" 0. Назад")
			cChoice, cOk := a.menuChoice()
			if !cOk || match(cChoice, "0", "q") {
				continue
			}
			switch {
			case match(cChoice, "1", "a", "все"):
				fc.HasCash = nil
				fc.MinCash = nil
				fc.MaxCash = nil
			case match(cChoice, "2", "+"):
				b := true
				fc.HasCash = &b
				fc.MinCash = nil
				fc.MaxCash = nil
			case match(cChoice, "3", "-"):
				b := false
				fc.HasCash = &b
				fc.MinCash = nil
				fc.MaxCash = nil
			case match(cChoice, "4"):
				valStr := a.dialog("Минимальный кэш (0 — отмена):", "")
				if !isCancel(valStr) && valStr != "" {
					if n, err := strconv.ParseFloat(valStr, 64); err == nil {
						fc.HasCash = nil
						fc.MinCash = &n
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

		case match(choice, "8", "c", "с", "reset"):
			// Reset all filters
			fc = calendar.FilterCriteria{}
			periodDesc = "Все даты"
			fmt.Println(color.Green("✓ Все фильтры сброшены"))
		}
	}
}
