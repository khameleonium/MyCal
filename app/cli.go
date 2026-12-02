package app

import (
	"fmt"
	"os"
	"strings"

	"mycalendar/calendar"
	"mycalendar/color"
	"mycalendar/parser"
)

// RunCLI dispatches a non-interactive subcommand. It returns false (and prints
// help) for an unknown command.
func (a *App) RunCLI(cmd string, args []string) bool {
	a.reportWarnings()
	switch strings.ToLower(cmd) {
	case "add", "a":
		a.addByArgs(args)
	case "view", "v":
		a.viewByArgs(args)
	case "delete", "d", "del":
		a.deleteByArgs(args)
	case "export", "e", "x":
		a.exportByArgs(args)
	case "import", "i":
		a.importByArgs(args)
	case "undo", "u":
		a.undoCLI()
	case "color", "col", "цвет":
		if len(args) == 0 {
			fmt.Println(color.Yellow("Использование: mycal color <id> [цвет|clear]"))
			fmt.Println("  Примеры: mycal color 20261114-0900-01 red | #ef4444 | clear")
		} else if len(args) == 1 {
			a.setColorCLI(args[0], "")
		} else {
			a.setColorCLI(args[0], args[1])
		}
	case "today", "t":
		a.todayView()
	case "filter", "f", "фильтр":
		a.filterCLI(args)
	case "type", "types", "тип", "типы":
		if len(args) == 0 {
			a.viewByTypes()
		} else {
			typeFilter := strings.Join(args, " ")
			filtered := filterSessionsByTypes(a.svc.All(), []string{typeFilter})
			a.renderList(filtered, formatTypesLabel("Все записи", []string{typeFilter}))
		}
	case "week", "w":
		a.renderList(a.svc.Week(a.today()), weekLabel(a.today()))
	case "month", "m":
		a.renderList(a.svc.Month(a.today()), monthLabel(a.today()))
	case "help", "-h", "--help", "/?":
		PrintHelp()
	default:
		fmt.Fprintf(os.Stderr, "Неизвестная команда: %s\n\n", cmd)
		PrintHelp()
		return false
	}
	return true
}

func (a *App) addByArgs(args []string) {
	if len(args) == 0 {
		a.addLoop(true, nil)
		return
	}
	date, err := parser.ParseDate(strings.Join(args, " "), a.today())
	if err != nil {
		fmt.Println(color.Yellow(warnMark + " Неверный формат даты, переход в интерактивный режим."))
		a.addLoop(true, nil)
		return
	}
	a.addLoop(true, &date)
}

func (a *App) viewByArgs(args []string) {
	if len(args) == 0 {
		a.viewMenu()
		return
	}
	typeFilter, remaining := extractTypeArg(args)
	statusFilter, remaining := extractStatusArg(remaining)
	if len(remaining) == 0 {
		if typeFilter != "" || statusFilter != "" {
			fc := calendar.FilterCriteria{}
			if typeFilter != "" {
				fc.Types = []string{typeFilter}
			}
			if statusFilter != "" {
				fc.Statuses = []string{statusFilter}
			}
			filtered := calendar.FilterSessions(a.svc.All(), fc)
			a.renderList(filtered, "Все записи ["+fc.Summary()+"]")
			return
		}
		a.viewMenu()
		return
	}
	if len(remaining) == 1 && (remaining[0] == "type" || remaining[0] == "types" || remaining[0] == "тип" || remaining[0] == "типы") {
		a.viewByTypes()
		return
	}
	arg := strings.Join(remaining, " ")
	start, end, err := parser.ParsePeriod(arg, a.today())
	if err != nil {
		fmt.Println(color.Red(errMark + " Неверный формат периода: " + arg))
		return
	}
	sessions := a.svc.InRange(start, end)
	label := parser.FormatDate(start) + " — " + parser.FormatDate(end)
	if typeFilter != "" || statusFilter != "" {
		fc := calendar.FilterCriteria{}
		if typeFilter != "" {
			fc.Types = []string{typeFilter}
		}
		if statusFilter != "" {
			fc.Statuses = []string{statusFilter}
		}
		sessions = calendar.FilterSessions(sessions, fc)
		label += " [" + fc.Summary() + "]"
	}
	a.renderList(sessions, label)
}

func (a *App) deleteByArgs(args []string) {
	if len(args) == 0 {
		a.deleteMenu()
		return
	}
	arg := strings.Join(args, " ")
	if _, ok := a.svc.ByID(arg); ok {
		a.deleteByID(arg)
		return
	}
	start, end, err := parser.ParsePeriod(arg, a.today())
	if err != nil {
		fmt.Println(color.Red(errMark + " Не распознаны ни ID, ни период: " + arg))
		return
	}
	start, end = calendar.DayStart(start), calendar.DayStart(end)
	a.deleteSpan(a.svc.InRange(start, end), start, end,
		parser.FormatDate(start)+" — "+parser.FormatDate(end))
}

func (a *App) exportByArgs(args []string) {
	if len(args) == 0 {
		a.exportMenu()
		return
	}
	typeFilter, remaining := extractTypeArg(args)
	statusFilter, remaining := extractStatusArg(remaining)
	if len(remaining) == 0 {
		if typeFilter != "" || statusFilter != "" {
			fc := calendar.FilterCriteria{}
			if typeFilter != "" {
				fc.Types = []string{typeFilter}
			}
			if statusFilter != "" {
				fc.Statuses = []string{statusFilter}
			}
			filtered := calendar.FilterSessions(a.svc.All(), fc)
			a.exportCSV(filtered)
			return
		}
		a.exportMenu()
		return
	}
	if len(remaining) == 1 && (remaining[0] == "type" || remaining[0] == "types" || remaining[0] == "тип" || remaining[0] == "типы") {
		a.exportByTypes()
		return
	}
	arg := strings.Join(remaining, " ")
	start, end, err := parser.ParsePeriod(arg, a.today())
	if err != nil {
		fmt.Println(color.Red(errMark + " Неверный формат периода: " + arg))
		return
	}
	sessions := a.svc.InRange(start, end)
	if typeFilter != "" || statusFilter != "" {
		fc := calendar.FilterCriteria{}
		if typeFilter != "" {
			fc.Types = []string{typeFilter}
		}
		if statusFilter != "" {
			fc.Statuses = []string{statusFilter}
		}
		sessions = calendar.FilterSessions(sessions, fc)
	}
	a.exportCSV(sessions)
}
