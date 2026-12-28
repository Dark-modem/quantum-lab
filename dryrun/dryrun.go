// Package dryrun is the lab scenario dry-run executor: it walks the
// 173-scenario plan (quantum-lab PR #1) and reports every scenario as
// not_executed with its prerequisites, acceptance criteria and required
// evidence. It never runs a server test; real execution is gated by
// the Senior Manager readiness checklist. Stdlib only.
package dryrun

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// Scenario is one lab test scenario from the plan.
type Scenario struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Acceptance string   `json:"acceptance"`
	Evidence   []string `json:"evidence"`
}

// CorePlan is one core's scenario list.
type CorePlan struct {
	Core      string     `json:"core"`
	Scenarios []Scenario `json:"scenarios"`
}

// Plan is the lab test plan document.
type Plan struct {
	PlanVersion       int        `json:"plan_version"`
	ServerPrereq      string     `json:"server_prerequisite"`
	Execution         string     `json:"execution"`
	Cores             []CorePlan `json:"cores"`
	ScenarioCount     int        `json:"scenario_count"`
	ServerTestRun     bool       `json:"server_test_run"`
	ReadinessGate     string     `json:"readiness_gate"`
}

// Result is one dry-run scenario outcome: always not_executed.
type Result struct {
	Core       string
	ScenarioID string
	Status     string // always "not_executed"
	Acceptance string
	Evidence   []string
}

// Report is the full dry-run outcome.
type Report struct {
	Total        int
	NotExecuted  int
	PerCore      map[string]int
	Results      []Result
	ServerTestRun bool
}

// DryRun walks the plan without executing anything.
func DryRun(plan Plan) (Report, error) {
	if plan.PlanVersion != 1 {
		return Report{}, fmt.Errorf("plan_version must be 1")
	}
	if len(plan.Cores) != 14 {
		return Report{}, fmt.Errorf("exactly 14 cores required, got %d", len(plan.Cores))
	}
	report := Report{PerCore: map[string]int{}, ServerTestRun: false}
	for _, core := range plan.Cores {
		for _, scenario := range core.Scenarios {
			if scenario.ID == "" || scenario.Acceptance == "" || len(scenario.Evidence) == 0 {
				return Report{}, fmt.Errorf("%s: scenario needs id, acceptance, evidence", core.Core)
			}
			report.Results = append(report.Results, Result{
				Core: core.Core, ScenarioID: scenario.ID,
				Status: "not_executed", Acceptance: scenario.Acceptance,
				Evidence: scenario.Evidence,
			})
			report.PerCore[core.Core]++
			report.Total++
			report.NotExecuted++
		}
	}
	sort.Slice(report.Results, func(i, j int) bool {
		if report.Results[i].Core != report.Results[j].Core {
			return report.Results[i].Core < report.Results[j].Core
		}
		return report.Results[i].ScenarioID < report.Results[j].ScenarioID
	})
	return report, nil
}

// DryRunFile reads a plan file and dry-runs it.
func DryRunFile(path string) (Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Report{}, err
	}
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return Report{}, err
	}
	return DryRun(plan)
}
