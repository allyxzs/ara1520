package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

type Metric struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}
type Item struct {
	Title  string  `json:"title"`
	Detail string  `json:"detail"`
	Status string  `json:"status"`
	Value  float64 `json:"value"`
}
type Result struct {
	Agent    string   `json:"agent"`
	Score    float64  `json:"score"`
	Metrics  []Metric `json:"metrics"`
	Items    []Item   `json:"items"`
	Warnings []string `json:"warnings"`
	Steps    []string `json:"steps"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func (r Result) JSON() string {
	b, _ := json.MarshalIndent(r, "", "  ")
	return string(b)
}
func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
func trunc(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
var _ = fmt.Sprintf
type Decision struct {
	Text   string `json:"text"`
	Owner  string `json:"owner"`
	Due    string `json:"due"`
	Status string `json:"status"`
}
type Input struct {
	Meeting       string     `json:"meeting"`
	ReferenceDate string     `json:"reference_date"`
	Attendees     []string   `json:"attendees"`
	Decisions     []Decision `json:"decisions"`
}

func DemoInput() Input {
	return Input{Meeting: "Condominium board — December", ReferenceDate: "2026-12-18",
		Attendees: []string{"Ana", "Bruno", "Carla", "Diego"},
		Decisions: []Decision{
			{"Approve elevator maintenance contract", "Ana", "2026-12-20", "done"},
			{"Publish updated pool rules", "Bruno", "2026-12-10", "done"},
			{"Get three quotes for facade painting", "Carla", "2026-12-12", "open"},
			{"Schedule annual assembly", "Diego", "2027-01-15", "open"},
			{"Review garage camera coverage", "", "", "open"},
		}}
}

func Analyze(in Input) (Result, error) {
	if len(in.Decisions) == 0 {
		return Result{}, fmt.Errorf("no decisions")
	}
	ref := in.ReferenceDate
	if ref == "" {
		ref = "2026-12-18"
	}
	done, overdue := 0, 0
	owners := map[string]bool{}
	var items []Item
	var warnings []string
	seen := map[string]bool{}
	warn := func(c string) {
		if !seen[c] {
			seen[c] = true
			warnings = append(warnings, c)
		}
	}
	for _, d := range in.Decisions {
		status, value := "open_s", 50.0
		if d.Status == "done" {
			done++
			status, value = "done_s", 100
		} else if d.Owner == "" {
			status, value = "unassigned", 10
			warn("no_owner")
		} else if d.Due != "" && d.Due < ref {
			overdue++
			status, value = "overdue_s", 20
			warn("overdue_open")
		}
		if d.Owner != "" {
			owners[d.Owner] = true
		}
		if d.Due == "" && d.Status != "done" {
			warn("no_due")
		}
		owner, due := d.Owner, d.Due
		if owner == "" {
			owner = "—"
		}
		if due == "" {
			due = "—"
		}
		items = append(items, Item{d.Text, fmt.Sprintf("%s · %s", owner, due), status, value})
	}
	if len(in.Attendees) == 0 {
		warn("no_attendees")
	}
	total := float64(len(in.Decisions))
	completion := round1(float64(done) / total * 100)
	score := round1(clamp(completion-float64(len(warnings))*5, 0, 100))
	if warnings == nil {
		warnings = []string{}
	}
	return Result{Agent: agentID, Score: score,
		Metrics: []Metric{{"total", total}, {"done", float64(done)}, {"open", total - float64(done)}, {"overdue", float64(overdue)}, {"owners", float64(len(owners))}, {"completion", completion}},
		Items: items, Warnings: warnings,
		Steps: []string{"assign_owners", "set_due_dates", "review_overdue", "share_minutes"}}, nil
}
