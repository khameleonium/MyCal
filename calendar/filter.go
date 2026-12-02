package calendar

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"mycalendar/models"
)

const (
	// EmptyTypeLabel represents an unset/empty type in filter selectors.
	EmptyTypeLabel = "(без типа)"

	// EmptyStatusAltLabel is another common representation for empty status.
	EmptyStatusAltLabel = "(без статуса)"

	// SeriesMode filter options
	SeriesModeAll    = "all"
	SeriesModeSeries = "series_only"
	SeriesModeSingle = "single_only"

	// CashMode filter options
	CashModeAll      = "all"
	CashModeHasCash  = "has_cash" // any amount != 0 (both income > 0 and expense < 0)
	CashModePositive = "positive" // income only (> 0)
	CashModeNegative = "negative" // expense only (< 0)
	CashModeNoCash   = "no_cash"  // zero only (== 0)
)

// FilterCriteria defines a comprehensive set of filtering conditions
// that can be applied to a slice of sessions across Web, TUI, and CLI.
type FilterCriteria struct {
	Types         []string // Allowed types (case-insensitive); supports EmptyTypeLabel or ""
	StatsTypes    []string // Types counted in statistics calculation (empty = all)
	Statuses      []string // Allowed statuses (case-insensitive); supports EmptyStatusLabel or ""
	StatsStatuses []string // Statuses counted in statistics calculation (empty = all)
	OnlyUncounted bool     // When true, matches only sessions excluded from stats
	DateFrom      string   // YYYY-MM-DD (inclusive)
	DateTo        string   // YYYY-MM-DD (inclusive)
	TimeFrom      string   // HH:MM (inclusive)
	TimeTo        string   // HH:MM (inclusive)
	MinDuration   int      // minutes (0 = ignored)
	MaxDuration   int      // minutes (0 = ignored)
	MinCash       *float64 // minimum cash amount (inclusive)
	MaxCash       *float64 // maximum cash amount (inclusive)
	HasCash       *bool    // true = only cash != 0, false = only cash == 0, nil = any
	CashMode      string   // CashModeAll, CashModeHasCash, CashModePositive, CashModeNegative, CashModeNoCash
	SeriesMode    string   // SeriesModeAll, SeriesModeSeries, SeriesModeSingle
	Query         string   // full text search across Name, Notes, Type, Status
}

// IsEmpty reports whether no filter conditions are active.
func (fc FilterCriteria) IsEmpty() bool {
	return len(fc.Types) == 0 &&
		len(fc.StatsTypes) == 0 &&
		len(fc.Statuses) == 0 &&
		len(fc.StatsStatuses) == 0 &&
		!fc.OnlyUncounted &&
		fc.DateFrom == "" &&
		fc.DateTo == "" &&
		fc.TimeFrom == "" &&
		fc.TimeTo == "" &&
		fc.MinDuration <= 0 &&
		fc.MaxDuration <= 0 &&
		fc.MinCash == nil &&
		fc.MaxCash == nil &&
		fc.HasCash == nil &&
		(fc.CashMode == "" || fc.CashMode == CashModeAll) &&
		(fc.SeriesMode == "" || fc.SeriesMode == SeriesModeAll) &&
		strings.TrimSpace(fc.Query) == ""
}

// ActiveCount returns the number of active distinct filter constraints.
func (fc FilterCriteria) ActiveCount() int {
	count := 0
	if len(fc.Types) > 0 {
		count++
	}
	if len(fc.StatsTypes) > 0 {
		count++
	}
	if len(fc.Statuses) > 0 {
		count++
	}
	if len(fc.StatsStatuses) > 0 {
		count++
	}
	if fc.OnlyUncounted {
		count++
	}
	if fc.DateFrom != "" || fc.DateTo != "" {
		count++
	}
	if fc.TimeFrom != "" || fc.TimeTo != "" {
		count++
	}
	if fc.MinDuration > 0 || fc.MaxDuration > 0 {
		count++
	}
	if (fc.CashMode != "" && fc.CashMode != CashModeAll) || fc.MinCash != nil || fc.MaxCash != nil || fc.HasCash != nil {
		count++
	}
	if fc.SeriesMode == SeriesModeSeries || fc.SeriesMode == SeriesModeSingle {
		count++
	}
	if strings.TrimSpace(fc.Query) != "" {
		count++
	}
	return count
}

// Match reports whether a single session satisfies all active criteria.
func (fc FilterCriteria) Match(s models.Session) bool {
	// 0. Only uncounted in statistics
	if fc.OnlyUncounted {
		if !IsSessionExcludedFromStats(s, fc.StatsTypes, fc.StatsStatuses) {
			return false
		}
	}
	// 1. Type filter
	if len(fc.Types) > 0 {
		if len(fc.Types) == 1 && fc.Types[0] == "__none__" {
			return false
		}
		matchedType := false
		sessType := strings.TrimSpace(s.Type)
		for _, req := range fc.Types {
			req = strings.TrimSpace(req)
			if req == "" || req == EmptyTypeLabel || strings.EqualFold(req, "(пусто)") {
				if sessType == "" {
					matchedType = true
					break
				}
			} else if strings.EqualFold(sessType, req) {
				matchedType = true
				break
			}
		}
		if !matchedType {
			return false
		}
	}

	// 2. Status filter
	if len(fc.Statuses) > 0 {
		if len(fc.Statuses) == 1 && fc.Statuses[0] == "__none__" {
			return false
		}
		matchedStatus := false
		sessStatus := strings.TrimSpace(s.Status)
		for _, req := range fc.Statuses {
			req = strings.TrimSpace(req)
			if req == "" || req == EmptyStatusLabel || req == EmptyStatusAltLabel || strings.EqualFold(req, "(пусто)") {
				if sessStatus == "" {
					matchedStatus = true
					break
				}
			} else if strings.EqualFold(sessStatus, req) {
				matchedStatus = true
				break
			}
		}
		if !matchedStatus {
			return false
		}
	}

	// 3. Date range filter
	if fc.DateFrom != "" || fc.DateTo != "" {
		d := s.Date()
		if d == "" {
			return false
		}
		if fc.DateFrom != "" && d < fc.DateFrom {
			return false
		}
		if fc.DateTo != "" && d > fc.DateTo {
			return false
		}
	}

	// 4. Time range filter
	if fc.TimeFrom != "" || fc.TimeTo != "" {
		t := strings.TrimSpace(s.Time)
		if t != "" {
			// Normalize to HH:MM if e.g. "9:00"
			if len(t) == 4 && t[1] == ':' {
				t = "0" + t
			}
			if fc.TimeFrom != "" && t < fc.TimeFrom {
				return false
			}
			if fc.TimeTo != "" && t > fc.TimeTo {
				return false
			}
		}
	}

	// 5. Duration filter
	if fc.MinDuration > 0 && s.Duration < fc.MinDuration {
		return false
	}
	if fc.MaxDuration > 0 && s.Duration > fc.MaxDuration {
		return false
	}

	// 6. Cash filter
	if fc.CashMode != "" && fc.CashMode != CashModeAll {
		switch fc.CashMode {
		case CashModeHasCash, "any_cash":
			if s.Cash == 0 {
				return false
			}
		case CashModePositive, "income", ">0":
			if s.Cash <= 0 {
				return false
			}
		case CashModeNegative, "expense", "<0":
			if s.Cash >= 0 {
				return false
			}
		case CashModeNoCash, "zero", "=0":
			if s.Cash != 0 {
				return false
			}
		}
	} else if fc.HasCash != nil {
		if *fc.HasCash && s.Cash == 0 {
			return false
		}
		if !*fc.HasCash && s.Cash != 0 {
			return false
		}
	}
	if fc.MinCash != nil && s.Cash < *fc.MinCash {
		return false
	}
	if fc.MaxCash != nil && s.Cash > *fc.MaxCash {
		return false
	}

	// 7. Series filter
	switch fc.SeriesMode {
	case SeriesModeSeries, "series":
		if strings.TrimSpace(s.SeriesID) == "" {
			return false
		}
	case SeriesModeSingle, "single":
		if strings.TrimSpace(s.SeriesID) != "" {
			return false
		}
	}

	// 8. Query full-text filter
	if q := strings.TrimSpace(fc.Query); q != "" {
		if !Matches(s, q) {
			return false
		}
	}

	return true
}

// FilterSessions filters a slice of sessions by the given criteria,
// preserving the original slice order.
func FilterSessions(sessions []models.Session, criteria FilterCriteria) []models.Session {
	if criteria.IsEmpty() {
		return sessions
	}
	var res []models.Session
	for _, s := range sessions {
		if criteria.Match(s) {
			res = append(res, s)
		}
	}
	return res
}

// ParseFilterQuery parses a user-entered search query that may contain key:value
// or key=value directives like "type:работа", "status:done", "cash:>1000", "dur:>60",
// "series:yes", "--type=спорт", and free text words. Quoted values are supported.
func ParseFilterQuery(input string) FilterCriteria {
	var fc FilterCriteria
	parts := splitTokensWithQuotes(input)
	var freeText []string

	for _, part := range parts {
		sepIdx := strings.IndexAny(part, ":=")
		if sepIdx > 0 {
			rawKey := part[:sepIdx]
			key := strings.ToLower(strings.TrimLeft(rawKey, "-"))
			val := strings.Trim(part[sepIdx+1:], `"'`)

			switch key {
			case "type", "t", "cat", "тип", "т":
				for _, t := range strings.Split(val, ",") {
					t = strings.TrimSpace(t)
					if t != "" {
						fc.Types = append(fc.Types, t)
					}
				}
			case "status", "st", "s", "статус", "ст":
				for _, st := range strings.Split(val, ",") {
					st = strings.TrimSpace(st)
					if st != "" {
						fc.Statuses = append(fc.Statuses, st)
					}
				}
			case "from", "start", "after", "с", "от":
				fc.DateFrom = val
			case "to", "end", "before", "по", "до":
				fc.DateTo = val
			case "time_from", "time_after", "время_с", "время_от":
				fc.TimeFrom = val
			case "time_to", "time_before", "время_по", "время_до":
				fc.TimeTo = val
			case "dur", "duration", "длит", "длительность", "мин_длит":
				if strings.HasPrefix(val, ">=") {
					if n, err := strconv.Atoi(val[2:]); err == nil {
						fc.MinDuration = n
					}
				} else if strings.HasPrefix(val, ">") {
					if n, err := strconv.Atoi(val[1:]); err == nil {
						fc.MinDuration = n + 1
					}
				} else if strings.HasPrefix(val, "<=") {
					if n, err := strconv.Atoi(val[2:]); err == nil {
						fc.MaxDuration = n
					}
				} else if strings.HasPrefix(val, "<") {
					if n, err := strconv.Atoi(val[1:]); err == nil {
						fc.MaxDuration = n - 1
					}
				} else if n, err := strconv.Atoi(val); err == nil {
					fc.MinDuration = n
					fc.MaxDuration = n
				}
			case "cash", "money", "кэш", "деньги":
				bTrue := true
				bFalse := false
				if strings.EqualFold(val, "positive") || strings.EqualFold(val, "income") || val == ">0" ||
					strings.EqualFold(val, "доход") || strings.EqualFold(val, "доходы") || strings.EqualFold(val, "+") {
					fc.CashMode = CashModePositive
					fc.HasCash = &bTrue
				} else if strings.EqualFold(val, "negative") || strings.EqualFold(val, "expense") || val == "<0" ||
					strings.EqualFold(val, "расход") || strings.EqualFold(val, "расходы") || strings.EqualFold(val, "-") {
					fc.CashMode = CashModeNegative
					fc.HasCash = &bTrue
				} else if strings.EqualFold(val, "no") || strings.EqualFold(val, "false") || val == "0" || val == "=0" ||
					strings.EqualFold(val, "нет") || strings.EqualFold(val, "без") || strings.EqualFold(val, "ноль") {
					fc.CashMode = CashModeNoCash
					fc.HasCash = &bFalse
				} else if strings.EqualFold(val, "yes") || strings.EqualFold(val, "true") || strings.EqualFold(val, "any") ||
					strings.EqualFold(val, "да") || strings.EqualFold(val, "есть") || val == "!=0" || val == "≠0" {
					fc.CashMode = CashModeHasCash
					fc.HasCash = &bTrue
				} else if strings.HasPrefix(val, ">=") {
					if num, err := strconv.ParseFloat(val[2:], 64); err == nil {
						fc.MinCash = &num
					}
				} else if strings.HasPrefix(val, ">") {
					if num, err := strconv.ParseFloat(val[1:], 64); err == nil {
						v := num + 0.01
						fc.MinCash = &v
					}
				} else if strings.HasPrefix(val, "<=") {
					if num, err := strconv.ParseFloat(val[2:], 64); err == nil {
						fc.MaxCash = &num
					}
				} else if strings.HasPrefix(val, "<") {
					if num, err := strconv.ParseFloat(val[1:], 64); err == nil {
						v := num - 0.01
						fc.MaxCash = &v
					}
				}
			case "min_cash", "мин_кэш":
				if num, err := strconv.ParseFloat(val, 64); err == nil {
					fc.MinCash = &num
				}
			case "max_cash", "макс_кэш":
				if num, err := strconv.ParseFloat(val, 64); err == nil {
					fc.MaxCash = &num
				}
			case "uncounted", "nostats", "неучтенные", "не_учтенные", "без_учета":
				fc.OnlyUncounted = strings.EqualFold(val, "yes") || strings.EqualFold(val, "true") || strings.EqualFold(val, "1") ||
					strings.EqualFold(val, "да") || val == ""
			case "series", "repeat", "серия", "серии", "повтор", "повторы":
				if strings.EqualFold(val, "yes") || strings.EqualFold(val, "true") || strings.EqualFold(val, "1") ||
					strings.EqualFold(val, "да") || strings.EqualFold(val, "серии") {
					fc.SeriesMode = SeriesModeSeries
				} else if strings.EqualFold(val, "no") || strings.EqualFold(val, "false") || strings.EqualFold(val, "0") ||
					strings.EqualFold(val, "нет") || strings.EqualFold(val, "одиночные") {
					fc.SeriesMode = SeriesModeSingle
				} else {
					fc.SeriesMode = SeriesModeAll
				}
			default:
				freeText = append(freeText, part)
			}
		} else {
			freeText = append(freeText, part)
		}
	}

	if len(freeText) > 0 {
		fc.Query = strings.Join(freeText, " ")
	}

	return fc
}

func splitTokensWithQuotes(input string) []string {
	var tokens []string
	var cur strings.Builder
	inQuote := false
	var quoteChar rune

	for _, r := range input {
		switch {
		case !inQuote && (r == '"' || r == '\''):
			inQuote = true
			quoteChar = r
			cur.WriteRune(r)
		case inQuote && r == quoteChar:
			inQuote = false
			cur.WriteRune(r)
		case !inQuote && unicode.IsSpace(r):
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens
}

// Summary returns a concise human-readable description of active filters.
func (fc FilterCriteria) Summary() string {
	if fc.IsEmpty() {
		return "Все записи"
	}
	var parts []string
	if len(fc.Types) > 0 {
		parts = append(parts, fmt.Sprintf("Тип: %s", strings.Join(fc.Types, ", ")))
	}
	if len(fc.Statuses) > 0 {
		parts = append(parts, fmt.Sprintf("Статус: %s", strings.Join(fc.Statuses, ", ")))
	}
	if fc.DateFrom != "" && fc.DateTo != "" {
		parts = append(parts, fmt.Sprintf("Дата: %s..%s", fc.DateFrom, fc.DateTo))
	} else if fc.DateFrom != "" {
		parts = append(parts, fmt.Sprintf("Дата: с %s", fc.DateFrom))
	} else if fc.DateTo != "" {
		parts = append(parts, fmt.Sprintf("Дата: до %s", fc.DateTo))
	}
	if fc.CashMode != "" && fc.CashMode != CashModeAll {
		switch fc.CashMode {
		case CashModeHasCash:
			parts = append(parts, "С кэшем (≠ 0)")
		case CashModePositive:
			parts = append(parts, "Кэш > 0")
		case CashModeNegative:
			parts = append(parts, "Кэш < 0")
		case CashModeNoCash:
			parts = append(parts, "Без кэша (= 0)")
		}
	} else if fc.HasCash != nil {
		if *fc.HasCash {
			parts = append(parts, "С кэшем")
		} else {
			parts = append(parts, "Без кэша")
		}
	} else if fc.MinCash != nil || fc.MaxCash != nil {
		if fc.MinCash != nil && fc.MaxCash != nil {
			parts = append(parts, fmt.Sprintf("Кэш: %.2f..%.2f", *fc.MinCash, *fc.MaxCash))
		} else if fc.MinCash != nil {
			parts = append(parts, fmt.Sprintf("Кэш: >= %.2f", *fc.MinCash))
		} else if fc.MaxCash != nil {
			parts = append(parts, fmt.Sprintf("Кэш: <= %.2f", *fc.MaxCash))
		}
	}
	if fc.OnlyUncounted {
		parts = append(parts, "Только неучтённые в статистике")
	}
	if fc.SeriesMode == SeriesModeSeries {
		parts = append(parts, "Только серии")
	} else if fc.SeriesMode == SeriesModeSingle {
		parts = append(parts, "Только одиночные")
	}
	if fc.MinDuration > 0 || fc.MaxDuration > 0 {
		if fc.MinDuration > 0 && fc.MaxDuration > 0 {
			parts = append(parts, fmt.Sprintf("Длительность: %d..%dм", fc.MinDuration, fc.MaxDuration))
		} else if fc.MinDuration > 0 {
			parts = append(parts, fmt.Sprintf("Длительность: >= %dм", fc.MinDuration))
		} else if fc.MaxDuration > 0 {
			parts = append(parts, fmt.Sprintf("Длительность: <= %dм", fc.MaxDuration))
		}
	}
	if strings.TrimSpace(fc.Query) != "" {
		parts = append(parts, fmt.Sprintf("Текст: %q", fc.Query))
	}
	return strings.Join(parts, " | ")
}
