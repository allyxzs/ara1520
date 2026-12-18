package main

import "testing"

func TestDemoMinutes(t *testing.T) {
	res, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 5 || res.Metrics[1].Value != 2 || res.Metrics[3].Value != 1 {
		t.Fatalf("unexpected demo: %+v", res)
	}
	if res.Items[2].Status != "overdue_s" || res.Items[4].Status != "unassigned" {
		t.Fatalf("statuses: %+v", res.Items)
	}
}
func TestAllDoneScoresHigh(t *testing.T) {
	res, _ := Analyze(Input{Attendees: []string{"Ana"}, Decisions: []Decision{{"A", "Ana", "2026-12-01", "done"}, {"B", "Ana", "2026-12-02", "done"}}})
	if res.Score != 100 || len(res.Warnings) != 0 {
		t.Fatalf("score/warnings: %+v", res)
	}
}
func TestEmptyDecisionsError(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("expected error")
	}
}
func TestNoAttendeesWarns(t *testing.T) {
	res, _ := Analyze(Input{Decisions: []Decision{{"A", "Ana", "2027-01-01", "open"}}})
	found := false
	for _, w := range res.Warnings {
		if w == "no_attendees" {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings: %v", res.Warnings)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	res, _ := Analyze(DemoInput())
	if GraficoSVG(res) != GraficoSVG(res) {
		t.Fatal("grafico not deterministic")
	}
}
