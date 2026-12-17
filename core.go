package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 1168 — Caregiver Support (Apoio de Cuidadores)
// Practical, local planning aid: maps caregiver load, delegable tasks,
// support-network capacity and breaks, then builds a weekly relief plan.
// It does NOT replace health or psychosocial professionals.

type Task struct {
	Name      string  `json:"name"`
	Hours     float64 `json:"hours"`
	Delegable bool    `json:"delegable"`
	Category  string  `json:"category,omitempty"`
}

type Helper struct {
	Name           string  `json:"name"`
	Relation       string  `json:"relation,omitempty"`
	HoursAvailable float64 `json:"hours_available"`
}

type Input struct {
	Caregiver     string   `json:"caregiver"`
	HoursPerWeek  float64  `json:"hours_per_week"`
	SleepHours    float64  `json:"sleep_hours"`
	BreaksPerWeek int      `json:"breaks_per_week"`
	Tasks         []Task   `json:"tasks"`
	Network       []Helper `json:"network"`
}

type Assignment struct {
	Task   string  `json:"task"`
	Helper string  `json:"helper"`
	Hours  float64 `json:"hours"`
}

type BreakSlot struct {
	Day     string `json:"day"`
	Minutes int    `json:"minutes"`
	Kind    string `json:"kind"`
}

type Plan struct {
	Caregiver       string       `json:"caregiver"`
	LoadScore       int          `json:"load_score"`
	Band            string       `json:"band"`
	TotalTaskHours  float64      `json:"total_task_hours"`
	DelegableHours  float64      `json:"delegable_hours"`
	NetworkHours    float64      `json:"network_hours"`
	ReliefHours     float64      `json:"relief_hours"`
	CoveragePct     float64      `json:"coverage_pct"`
	BreakDeficit    int          `json:"break_deficit"`
	ProjectedScore  int          `json:"projected_score"`
	Assignments     []Assignment `json:"assignments"`
	BreakPlan       []BreakSlot  `json:"break_plan"`
	Recommendations []string     `json:"recommendations"`
	Disclaimer      string       `json:"disclaimer"`
}

const Disclaimer = "Planning aid only: it does not replace health, medical or psychosocial professionals. If you feel overwhelmed or unsafe, seek professional or local support services."

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func bandFor(score int) string {
	switch {
	case score < 35:
		return "light"
	case score < 55:
		return "moderate"
	case score < 75:
		return "heavy"
	default:
		return "overload"
	}
}

// loadScore: hours (0-50) + sleep deficit (0-18) + break deficit (0-15)
// + solo care with no network (0-12), capped at 100.
func loadScore(hours, sleep float64, breaks int, networkHours float64) int {
	s := math.Min(hours, 60) / 60 * 50
	if sleep > 0 && sleep < 8 {
		s += math.Min((8-sleep)*6, 18)
	}
	if breaks < 7 {
		s += math.Min(float64(7-breaks)*3, 15)
	}
	if networkHours <= 0 {
		s += 12
	} else if networkHours < 4 {
		s += 6
	}
	if s > 100 {
		s = 100
	}
	if s < 0 {
		s = 0
	}
	return int(math.Round(s))
}

func Analyze(in Input) (Plan, error) {
	if strings.TrimSpace(in.Caregiver) == "" {
		return Plan{}, fmt.Errorf("caregiver is required")
	}
	if in.HoursPerWeek < 0 || in.HoursPerWeek > 168 {
		return Plan{}, fmt.Errorf("hours_per_week must be between 0 and 168")
	}
	if in.SleepHours < 0 || in.SleepHours > 24 {
		return Plan{}, fmt.Errorf("sleep_hours must be between 0 and 24")
	}
	if in.BreaksPerWeek < 0 || in.BreaksPerWeek > 70 {
		return Plan{}, fmt.Errorf("breaks_per_week must be between 0 and 70")
	}
	var total, delegable, network float64
	for _, t := range in.Tasks {
		if strings.TrimSpace(t.Name) == "" || t.Hours < 0 {
			return Plan{}, fmt.Errorf("each task needs a name and hours >= 0")
		}
		total += t.Hours
		if t.Delegable {
			delegable += t.Hours
		}
	}
	for _, h := range in.Network {
		if strings.TrimSpace(h.Name) == "" || h.HoursAvailable < 0 {
			return Plan{}, fmt.Errorf("each helper needs a name and hours_available >= 0")
		}
		network += h.HoursAvailable
	}

	// Assign delegable tasks (largest first) to helpers with most room left.
	tasks := append([]Task(nil), in.Tasks...)
	sort.SliceStable(tasks, func(i, j int) bool {
		if tasks[i].Hours != tasks[j].Hours {
			return tasks[i].Hours > tasks[j].Hours
		}
		return tasks[i].Name < tasks[j].Name
	})
	remaining := make([]float64, len(in.Network))
	for i, h := range in.Network {
		remaining[i] = h.HoursAvailable
	}
	assignments := []Assignment{}
	var relief float64
	for _, t := range tasks {
		if !t.Delegable || t.Hours == 0 {
			continue
		}
		best := -1
		for i := range remaining {
			if remaining[i] >= t.Hours && (best < 0 || remaining[i] > remaining[best]) {
				best = i
			}
		}
		if best < 0 { // partial cover by whoever has the most room
			for i := range remaining {
				if remaining[i] > 0 && (best < 0 || remaining[i] > remaining[best]) {
					best = i
				}
			}
			if best < 0 {
				continue
			}
			h := round1(remaining[best])
			assignments = append(assignments, Assignment{Task: t.Name, Helper: in.Network[best].Name, Hours: h})
			relief += h
			remaining[best] = 0
			continue
		}
		assignments = append(assignments, Assignment{Task: t.Name, Helper: in.Network[best].Name, Hours: round1(t.Hours)})
		relief += t.Hours
		remaining[best] -= t.Hours
	}
	sort.SliceStable(assignments, func(i, j int) bool {
		if assignments[i].Hours != assignments[j].Hours {
			return assignments[i].Hours > assignments[j].Hours
		}
		return assignments[i].Task < assignments[j].Task
	})

	breakDeficit := 7 - in.BreaksPerWeek
	if breakDeficit < 0 {
		breakDeficit = 0
	}
	days := []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	kinds := []string{"walk", "rest", "social", "walk", "rest", "social", "longer_pause"}
	breakPlan := make([]BreakSlot, 0, 7)
	for i, d := range days {
		mins := 30
		if i == 6 {
			mins = 120
		} else if in.BreaksPerWeek+i < 7 {
			mins = 45
		}
		breakPlan = append(breakPlan, BreakSlot{Day: d, Minutes: mins, Kind: kinds[i]})
	}

	score := loadScore(in.HoursPerWeek, in.SleepHours, in.BreaksPerWeek, network)
	projected := loadScore(math.Max(0, in.HoursPerWeek-relief), in.SleepHours, 7, math.Max(network, 4))

	recs := []string{}
	if delegable > 0 && relief < delegable {
		recs = append(recs, "delegate_more")
	}
	if relief > 0 {
		recs = append(recs, "confirm_assignments")
	}
	if breakDeficit > 0 {
		recs = append(recs, "schedule_breaks")
	}
	if network < 4 {
		recs = append(recs, "expand_network")
	}
	if in.SleepHours > 0 && in.SleepHours < 7 {
		recs = append(recs, "protect_sleep")
	}
	if score >= 75 {
		recs = append(recs, "seek_support")
	}
	if len(recs) == 0 {
		recs = append(recs, "keep_rhythm")
	}

	coverage := 0.0
	if delegable > 0 {
		coverage = round1(relief / delegable * 100)
	}
	return Plan{
		Caregiver: in.Caregiver, LoadScore: score, Band: bandFor(score),
		TotalTaskHours: round1(total), DelegableHours: round1(delegable),
		NetworkHours: round1(network), ReliefHours: round1(relief),
		CoveragePct: coverage, BreakDeficit: breakDeficit,
		ProjectedScore: projected, Assignments: assignments,
		BreakPlan: breakPlan, Recommendations: recs, Disclaimer: Disclaimer,
	}, nil
}

func DemoInput() Input {
	return Input{
		Caregiver: "Marina (fictional)", HoursPerWeek: 42, SleepHours: 6.5, BreaksPerWeek: 3,
		Tasks: []Task{
			{Name: "Medication and meals", Hours: 14, Delegable: false, Category: "care"},
			{Name: "Night supervision", Hours: 10, Delegable: false, Category: "care"},
			{Name: "Groceries and pharmacy", Hours: 4, Delegable: true, Category: "errands"},
			{Name: "House cleaning", Hours: 5, Delegable: true, Category: "home"},
			{Name: "Paperwork and calls", Hours: 3, Delegable: true, Category: "admin"},
			{Name: "Transport to appointments", Hours: 4, Delegable: true, Category: "errands"},
			{Name: "Companionship and walks", Hours: 2, Delegable: true, Category: "social"},
		},
		Network: []Helper{
			{Name: "Paulo", Relation: "brother", HoursAvailable: 6},
			{Name: "Ana", Relation: "neighbour", HoursAvailable: 4},
			{Name: "Community group", Relation: "volunteers", HoursAvailable: 3},
		},
	}
}

func Demo() Plan {
	p, _ := Analyze(DemoInput())
	return p
}
