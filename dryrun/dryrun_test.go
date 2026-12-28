package dryrun

import (
	"os"
	"testing"
)

func dryRun(t *testing.T) Report {
	t.Helper()
	path := os.Getenv("LAB_PLAN")
	if path == "" {
		path = "../lab-test-plan.v1.json"
	}
	report, err := DryRunFile(path)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	return report
}

func TestDryRunAllNotExecuted(t *testing.T) {
	report := dryRun(t)
	if report.Total != 173 || report.NotExecuted != 173 {
		t.Fatalf("total=%d not_executed=%d, want 173/173", report.Total, report.NotExecuted)
	}
	if report.ServerTestRun {
		t.Fatal("server test must not run in dry-run")
	}
	for _, result := range report.Results {
		if result.Status != "not_executed" {
			t.Fatalf("scenario %s status = %s", result.ScenarioID, result.Status)
		}
	}
}

func TestDryRunCovers14Cores(t *testing.T) {
	report := dryRun(t)
	if len(report.PerCore) != 14 {
		t.Fatalf("cores = %d, want 14", len(report.PerCore))
	}
	for core, count := range report.PerCore {
		if count < 10 {
			t.Fatalf("%s scenarios = %d, want at least S1-S10", core, count)
		}
	}
}

func TestDryRunRejectsBadPlan(t *testing.T) {
	if _, err := DryRun(Plan{PlanVersion: 2}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := DryRun(Plan{PlanVersion: 1}); err == nil {
		t.Fatal("expected error for missing cores")
	}
}
