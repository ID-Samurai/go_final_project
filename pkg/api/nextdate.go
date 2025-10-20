package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFmt = "20060102"

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	if y1 != y2 {
		return y1 > y2
	}
	if m1 != m2 {
		return m1 > m2
	}
	return d1 > d2
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("repeat is empty")
	}

	start, err := time.Parse(DateFmt, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("bad repeat format")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("bad repeat format")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days <= 0 || days > 400 {
			return "", errors.New("bad repeat format")
		}
		date := start
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(DateFmt), nil
	case "y":
		if len(parts) != 1 {
			return "", errors.New("bad repeat format")
		}
		date := start
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(DateFmt), nil
	case "w":
		if len(parts) != 2 {
			return "", errors.New("bad repeat format")
		}
		weekdaysCSV := parts[1]
		if strings.TrimSpace(weekdaysCSV) == "" {
			return "", errors.New("bad repeat format")
		}
		allowedWeek := make(map[int]bool)
		for _, s := range strings.Split(weekdaysCSV, ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				return "", errors.New("bad repeat format")
			}
			v, err := strconv.Atoi(s)
			if err != nil || v < 1 || v > 7 {
				return "", errors.New("bad repeat format")
			}
			allowedWeek[v] = true
		}
		date := start
		for {
			date = date.AddDate(0, 0, 1)
			wd := int(date.Weekday())
			wd = ((wd + 6) % 7) + 1
			if afterNow(date, now) && allowedWeek[wd] {
				break
			}
		}
		return date.Format(DateFmt), nil
	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("bad repeat format")
		}
		daysCSV := parts[1]
		monthsCSV := ""
		if len(parts) == 3 {
			monthsCSV = parts[2]
		}
		if strings.TrimSpace(daysCSV) == "" {
			return "", errors.New("bad repeat format")
		}

		allowedDay := make([]bool, 32)
		useLast := false
		usePrevLast := false
		for _, s := range strings.Split(daysCSV, ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				return "", errors.New("bad repeat format")
			}
			v, err := strconv.Atoi(s)
			if err != nil {
				return "", errors.New("bad repeat format")
			}
			if v == -1 {
				useLast = true
				continue
			}
			if v == -2 {
				usePrevLast = true
				continue
			}
			if v < 1 || v > 31 {
				return "", errors.New("bad repeat format")
			}
			allowedDay[v] = true
		}

		allowedMonth := make([]bool, 13)
		monthsSpecified := false
		if strings.TrimSpace(monthsCSV) != "" {
			monthsSpecified = true
			for _, s := range strings.Split(monthsCSV, ",") {
				s = strings.TrimSpace(s)
				if s == "" {
					return "", errors.New("bad repeat format")
				}
				v, err := strconv.Atoi(s)
				if err != nil || v < 1 || v > 12 {
					return "", errors.New("bad repeat format")
				}
				allowedMonth[v] = true
			}
		}

		isLastDay := func(dt time.Time) bool {
			y, m, _ := dt.Date()
			firstOfNext := time.Date(y, m, 1, 0, 0, 0, 0, dt.Location()).AddDate(0, 1, 0)
			lastOfThis := firstOfNext.AddDate(0, 0, -1)
			return dt.Day() == lastOfThis.Day()
		}
		isPrevLastDay := func(dt time.Time) bool {
			y, m, _ := dt.Date()
			firstOfNext := time.Date(y, m, 1, 0, 0, 0, 0, dt.Location()).AddDate(0, 1, 0)
			prevLast := firstOfNext.AddDate(0, 0, -2)
			return dt.Day() == prevLast.Day()
		}

		matches := func(dt time.Time) bool {
			if monthsSpecified && !allowedMonth[int(dt.Month())] {
				return false
			}
			d := dt.Day()
			if allowedDay[d] {
				return true
			}
			if useLast && isLastDay(dt) {
				return true
			}
			if usePrevLast && isPrevLastDay(dt) {
				return true
			}
			return false
		}

		date := start
		for {
			date = date.AddDate(0, 0, 1)
			if afterNow(date, now) && matches(date) {
				break
			}
		}
		return date.Format(DateFmt), nil
	default:
		return "", errors.New("unsupported repeat format")
	}
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	d := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var base time.Time
	var err error
	if nowStr == "" {
		base = time.Now()
	} else {
		base, err = time.Parse(DateFmt, nowStr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}

	next, err := NextDate(base, d, repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}
