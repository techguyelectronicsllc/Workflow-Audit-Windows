package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed report.html
var templateHTML []byte

type Session struct {
	Role           string
	PlannedSeconds int
	EndReason      string
	Seconds        int
	Paused         int
	Rows           []Entry
	Returns        map[string]int
}
type Entry struct {
	App         string
	Seconds     int
	Visits      int
	Opens       int
	OpenSeconds int
}

func buildReport(s Session) ([]byte, error) {
	const marker = `<script type="application/json" id="audit-seed">null</script>`
	if bytes.Count(templateHTML, []byte(marker)) != 1 {
		return nil, fmt.Errorf("report template is missing the data field")
	}
	if len(s.Rows) == 0 || s.Seconds < 1 || s.Seconds > limitMS/1000 || s.Paused < 0 || s.Paused >= s.Seconds {
		return nil, fmt.Errorf("record a few seconds before saving a review")
	}
	total := 0
	for _, r := range s.Rows {
		if r.App == "" || r.Seconds < 0 || r.Visits < 0 || r.Visits > r.Seconds || r.Opens < 1 || r.Opens > r.OpenSeconds || r.OpenSeconds < r.Seconds || r.OpenSeconds > s.Seconds-s.Paused {
			return nil, fmt.Errorf("invalid app summary")
		}
		total += r.Seconds
	}
	if total == 0 || total > s.Seconds-s.Paused {
		return nil, fmt.Errorf("record a few seconds in a work app before saving")
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return bytes.Replace(templateHTML, []byte(marker), bytes.Replace([]byte(marker), []byte("null"), data, 1), 1), nil
}
