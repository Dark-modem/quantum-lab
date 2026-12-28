// Package labplan validates lab-test-plan.v1.json (lab PR #1).
// Go port of validate_lab_plan.py, same behavior. Stdlib only.
package labplan

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Cores lists the 14 roadmap cores in order.
var Cores = []string{
	"ctunnel", "frp", "backhaul", "rathole", "chisel", "wstunnel",
	"gost", "xray", "sing-box", "hysteria", "naive", "waterwall",
	"easytier", "udp2raw",
}

// Validate checks a decoded lab test plan; empty result means valid.
func Validate(plan map[string]interface{}) []string {
	var errors []string
	if v, ok := plan["plan_version"].(float64); !ok || v != 1 {
		errors = append(errors, "plan_version must be 1")
	}
	cores, _ := plan["cores"].([]interface{})
	names := make([]string, 0, len(cores))
	for _, raw := range cores {
		core, _ := raw.(map[string]interface{})
		name, _ := core["core"].(string)
		names = append(names, name)
	}
	if strings.Join(names, ",") != strings.Join(Cores, ",") {
		errors = append(errors, "cores must list all 14 roadmap cores in order")
	}
	for _, raw := range cores {
		core, _ := raw.(map[string]interface{})
		name, _ := core["core"].(string)
		if prerequisite, _ := core["server_prerequisite"].(string); prerequisite == "" {
			errors = append(errors, fmt.Sprintf(
				"%s: missing server prerequisite", name))
		}
		scenarios, _ := core["scenarios"].([]interface{})
		ids := map[string]bool{}
		for _, rawScenario := range scenarios {
			scenario, _ := rawScenario.(map[string]interface{})
			id, _ := scenario["id"].(string)
			ids[id] = true
			acceptance, _ := scenario["acceptance"].(string)
			evidence, _ := scenario["evidence"].([]interface{})
			if acceptance == "" || len(evidence) == 0 {
				errors = append(errors, fmt.Sprintf(
					"%s: acceptance and evidence required", id))
			}
		}
		if len(ids) != len(scenarios) || len(scenarios) == 0 {
			errors = append(errors, fmt.Sprintf(
				"%s: scenario ids must be unique and non-empty", name))
		}
	}
	return errors
}

// ValidateFile reads and validates a plan file.
func ValidateFile(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{err.Error()}
	}
	var plan map[string]interface{}
	if err := json.Unmarshal(data, &plan); err != nil {
		return []string{err.Error()}
	}
	return Validate(plan)
}
