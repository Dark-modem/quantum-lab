package labplan

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func loadPlan(t *testing.T) map[string]interface{} {
	t.Helper()
	path := os.Getenv("LAB_PLAN")
	if path == "" {
		path = "../lab-test-plan.v1.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read plan: %v", err)
	}
	var plan map[string]interface{}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	return plan
}

func TestValidPlan(t *testing.T) {
	if errors := Validate(loadPlan(t)); len(errors) != 0 {
		t.Fatalf("expected valid, got %v", errors)
	}
}

func TestCovers14Cores(t *testing.T) {
	plan := loadPlan(t)
	if len(plan["cores"].([]interface{})) != 14 {
		t.Fatal("plan must cover 14 cores")
	}
}

func TestMissingCoreRejected(t *testing.T) {
	plan := loadPlan(t)
	cores := plan["cores"].([]interface{})
	plan["cores"] = cores[:len(cores)-1]
	if len(Validate(plan)) == 0 {
		t.Fatal("expected error")
	}
}

func TestMissingEvidenceRejected(t *testing.T) {
	plan := loadPlan(t)
	first := plan["cores"].([]interface{})[0].(map[string]interface{})
	scenario := first["scenarios"].([]interface{})[0].(map[string]interface{})
	scenario["evidence"] = []interface{}{}
	if len(Validate(plan)) == 0 {
		t.Fatal("expected error")
	}
}

func TestEveryCoreHasVerifyScenarios(t *testing.T) {
	plan := loadPlan(t)
	for _, raw := range plan["cores"].([]interface{}) {
		core := raw.(map[string]interface{})
		found := false
		for _, rawScenario := range core["scenarios"].([]interface{}) {
			id := rawScenario.(map[string]interface{})["id"].(string)
			if strings.Contains(id, "-verify-") {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: no verify scenarios", core["core"])
		}
	}
}
