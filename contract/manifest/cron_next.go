package manifest

import (
	"strconv"
	"strings"
	"time"
)

type cronSets struct {
	minute, hour, dom, month, dow [64]bool
	domStar, dowStar              bool
}

func parseCronSets(expr string) (cronSets, bool) {
	if CheckCron(expr) != nil {
		return cronSets{}, false
	}
	fields := strings.Fields(expr)
	var s cronSets
	s.minute = fieldSet(cronFields[0], fields[0])
	s.hour = fieldSet(cronFields[1], fields[1])
	s.dom = fieldSet(cronFields[2], fields[2])
	s.month = fieldSet(cronFields[3], fields[3])
	s.dow = fieldSet(cronFields[4], fields[4])
	if s.dow[7] {
		s.dow[0] = true
	}
	s.domStar = fields[2] == "*"
	s.dowStar = fields[4] == "*"
	return s, true
}

func fieldSet(spec cronField, field string) [64]bool {
	var set [64]bool
	for _, part := range strings.Split(field, ",") {
		rangePart, stepText, hasStep := strings.Cut(part, "/")
		step := 1
		if hasStep {
			step, _ = strconv.Atoi(stepText)
			step = min(step, spec.max+1)
		}
		lo, hi := spec.min, spec.max
		if rangePart != "*" {
			a, b, isRange := strings.Cut(rangePart, "-")
			lo, _ = strconv.Atoi(a)
			hi = lo
			if isRange {
				hi, _ = strconv.Atoi(b)
			} else if hasStep {
				hi = spec.max
			}
		}
		for v := lo; v <= hi; v += step {
			set[v] = true
		}
	}
	return set
}

func (s cronSets) dayMatches(t time.Time) bool {
	dom := s.dom[t.Day()]
	dow := s.dow[int(t.Weekday())]
	switch {
	case s.domStar && s.dowStar:
		return true
	case s.domStar:
		return dow
	case s.dowStar:
		return dom
	default:
		return dom || dow
	}
}

func NextCron(expr string, loc *time.Location, after time.Time) (time.Time, bool) {
	sets, ok := parseCronSets(expr)
	if !ok {
		return time.Time{}, false
	}
	if loc == nil {
		loc = time.UTC
	}
	t := after.In(loc).Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		switch {
		case !sets.month[int(t.Month())]:
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, loc)
		case !sets.dayMatches(t):
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, loc)
		case !sets.hour[t.Hour()]:
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, loc)
		case !sets.minute[t.Minute()]:
			t = t.Add(time.Minute)
		default:
			return t, true
		}
	}
	return time.Time{}, false
}

func SpacedCron(expr string, minMinutes int) (spaced string, changed bool) {
	if minMinutes <= 1 {
		return expr, false
	}
	if minMinutes > 60 {
		minMinutes = 60
	}
	prefix, rest := "", strings.TrimSpace(expr)
	if first, after, ok := strings.Cut(rest, " "); ok && (strings.HasPrefix(first, "TZ=") || strings.HasPrefix(first, "CRON_TZ=")) {
		prefix, rest = first+" ", strings.TrimSpace(after)
	}
	sets, ok := parseCronSets(rest)
	if !ok {
		return expr, false
	}
	var all, kept []int
	for m := 0; m < 60; m++ {
		if !sets.minute[m] {
			continue
		}
		all = append(all, m)
		if len(kept) == 0 || m-kept[len(kept)-1] >= minMinutes {
			kept = append(kept, m)
		}
	}
	for len(kept) > 1 && kept[0]+60-kept[len(kept)-1] < minMinutes {
		kept = kept[:len(kept)-1]
	}
	if len(kept) == len(all) {
		return expr, false
	}
	minutes := make([]string, len(kept))
	for i, m := range kept {
		minutes[i] = strconv.Itoa(m)
	}
	fields := strings.Fields(rest)
	fields[0] = strings.Join(minutes, ",")
	return prefix + strings.Join(fields, " "), true
}
