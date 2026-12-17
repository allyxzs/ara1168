package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	a, b := Demo(), Demo()
	if a.LoadScore != b.LoadScore || a.ReliefHours != b.ReliefHours || len(a.Assignments) != len(b.Assignments) {
		t.Fatal("demo not deterministic")
	}
	if a.Band != "heavy" && a.Band != "overload" && a.Band != "moderate" {
		t.Fatalf("unexpected band %s score %d", a.Band, a.LoadScore)
	}
	if a.DelegableHours != 18 || a.NetworkHours != 13 {
		t.Fatalf("hours delegable=%v network=%v", a.DelegableHours, a.NetworkHours)
	}
	if a.ReliefHours <= 0 || a.ReliefHours > a.NetworkHours {
		t.Fatalf("relief %v", a.ReliefHours)
	}
	if a.ProjectedScore >= a.LoadScore {
		t.Fatalf("projected %d should improve on %d", a.ProjectedScore, a.LoadScore)
	}
	if len(a.BreakPlan) != 7 || a.BreakDeficit != 4 {
		t.Fatalf("break plan %d deficit %d", len(a.BreakPlan), a.BreakDeficit)
	}
	if !strings.Contains(a.Disclaimer, "does not replace") {
		t.Fatal("disclaimer missing")
	}
}

func TestBandsAndScore(t *testing.T) {
	if bandFor(10) != "light" || bandFor(40) != "moderate" || bandFor(60) != "heavy" || bandFor(90) != "overload" {
		t.Fatal("bands")
	}
	if loadScore(0, 8, 7, 10) != 0 {
		t.Fatal("zero load")
	}
	if loadScore(60, 4, 0, 0) < 90 {
		t.Fatal("max load")
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []Input{
		{},
		{Caregiver: "x", HoursPerWeek: 200},
		{Caregiver: "x", SleepHours: 30},
		{Caregiver: "x", Tasks: []Task{{Name: "", Hours: 1}}},
		{Caregiver: "x", Network: []Helper{{Name: "a", HoursAvailable: -1}}},
	} {
		if _, err := Analyze(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestNoNetworkRecommendsExpansion(t *testing.T) {
	p, err := Analyze(Input{Caregiver: "Solo", HoursPerWeek: 50, SleepHours: 5, BreaksPerWeek: 0,
		Tasks: []Task{{Name: "Errands", Hours: 5, Delegable: true}}})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(p.Recommendations, ",")
	for _, want := range []string{"expand_network", "schedule_breaks", "protect_sleep", "delegate_more"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %s in %s", want, joined)
		}
	}
	if len(p.Assignments) != 0 || p.CoveragePct != 0 {
		t.Fatal("no network should mean no assignments")
	}
}

func TestAssignmentsRespectCapacity(t *testing.T) {
	p := Demo()
	used := map[string]float64{}
	for _, a := range p.Assignments {
		used[a.Helper] += a.Hours
	}
	caps := map[string]float64{"Paulo": 6, "Ana": 4, "Community group": 3}
	for name, h := range used {
		if h > caps[name]+0.001 {
			t.Fatalf("%s over capacity: %v > %v", name, h, caps[name])
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG(Demo()) != GraficoSVG(Demo()) {
		t.Fatal("grafico not deterministic")
	}
	if !strings.Contains(GraficoSVG(Demo()), "ARA 1168") {
		t.Fatal("grafico title")
	}
}
