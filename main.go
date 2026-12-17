package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"
const port = 11680

func printPlan(p Plan) {
	fmt.Printf("Caregiver: %s\n", p.Caregiver)
	fmt.Printf("Load score: %d/100 (%s) -> projected %d/100 after relief\n", p.LoadScore, p.Band, p.ProjectedScore)
	fmt.Printf("Tasks %.1fh · delegable %.1fh · network %.1fh · relief %.1fh (%.1f%% of delegable) · break deficit %d\n",
		p.TotalTaskHours, p.DelegableHours, p.NetworkHours, p.ReliefHours, p.CoveragePct, p.BreakDeficit)
	fmt.Println("Assignments:")
	for _, a := range p.Assignments {
		fmt.Printf("- %-32s -> %-18s %.1fh\n", a.Task, a.Helper, a.Hours)
	}
	fmt.Println("Break plan:")
	for _, b := range p.BreakPlan {
		fmt.Printf("- %s %d min (%s)\n", b.Day, b.Minutes, b.Kind)
	}
	fmt.Printf("Recommendations: %v\n", p.Recommendations)
	fmt.Println(p.Disclaimer)
}

func usage() {
	fmt.Println("ARA 1168 — Caregiver Support")
	fmt.Println("Usage: ara1168 [--lang en|pt|es] <demo|plan exemplo/semana.json|grafico [path]|serve|--version>")
}

func main() {
	args := os.Args[1:]
	// Optional --lang en|pt|es (CLI headings stay in English; UI/READMEs are trilingual).
	for len(args) >= 2 && args[0] == "--lang" {
		if args[1] != "en" && args[1] != "pt" && args[1] != "es" {
			fmt.Fprintln(os.Stderr, "--lang must be en, pt or es")
			os.Exit(2)
		}
		args = args[2:]
	}
	if len(args) == 0 {
		usage()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1168", version)
	case "demo":
		fmt.Println("ARA 1168 — Caregiver Support (demo, 2026-12-17, fictional data)")
		printPlan(Demo())
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1168 plan exemplo/semana.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		p, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPlan(p)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(GraficoSVG(Demo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	case "serve":
		if err := Serve(port); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}
