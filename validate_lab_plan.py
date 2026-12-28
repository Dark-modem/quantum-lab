#!/usr/bin/env python3
"""Validate lab-test-plan.v1.json covers 14 cores (stdlib only)."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
CORES = ["ctunnel", "frp", "backhaul", "rathole", "chisel", "wstunnel",
         "gost", "xray", "sing-box", "hysteria", "naive", "waterwall",
         "easytier", "udp2raw"]


def validate(plan):
    errors = []
    if plan.get("plan_version") != 1:
        errors.append("plan_version must be 1")
    if [c["core"] for c in plan.get("cores", [])] != CORES:
        errors.append("cores must list all 14 roadmap cores in order")
    for core in plan.get("cores", []):
        if not core.get("server_prerequisite"):
            errors.append(f"{core['core']}: missing server prerequisite")
        ids = [s["id"] for s in core.get("scenarios", [])]
        if len(ids) != len(set(ids)) or not ids:
            errors.append(f"{core['core']}: scenario ids must be unique and non-empty")
        for scenario in core.get("scenarios", []):
            if not scenario.get("acceptance") or not scenario.get("evidence"):
                errors.append(f"{scenario['id']}: acceptance and evidence required")
    return errors


def main():
    plan = json.loads((ROOT / "lab-test-plan.v1.json").read_text())
    errors = validate(plan)
    for error in errors:
        print(f"FAIL: {error}")
    if not errors:
        total = sum(len(c["scenarios"]) for c in plan["cores"])
        print(f"lab test plan: 14 cores, {total} scenarios, all checks pass")
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())
