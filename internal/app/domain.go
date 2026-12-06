package app

import (
	"fmt"
	"math/rand"
	"strings"
)

const ProjectSlug = "deploy-guard"
const ProjectName = "Deploy Guard"
const ProjectTagline = "A risk gate that says no before a bad deploy reaches users"
const ProjectDescription = "Score release risk from checks, canary flags and service criticality, then approve, review or block the deploy."
const ResourceName = "Deployment"

var Actions = []Action{
	{Key: "approve", Label: "Approve"},
	{Key: "block", Label: "Block"},
	{Key: "rerun_checks", Label: "Re-run checks"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout v42", Owner: "payments", Fields: map[string]any{"service": "checkout", "version": "v42-canary", "checksPassed": 18, "checksTotal": 20, "phase": ""}},
		{Name: "search v18", Owner: "discovery", Fields: map[string]any{"service": "search", "version": "v18", "checksPassed": 20, "checksTotal": 20, "phase": ""}},
		{Name: "ledger v7", Owner: "payments", Fields: map[string]any{"service": "ledger", "version": "v7", "checksPassed": 12, "checksTotal": 20, "phase": ""}},
	}
}

func Defaults(it *Item) {
	if Num(it, "checksTotal") == 0 {
		SetNum(it, "checksTotal", 10)
	}
	if Str(it, "version") == "" {
		SetStr(it, "version", "v1")
	}
}

func Evaluate(it *Item) error {
	total := Num(it, "checksTotal")
	if total <= 0 {
		total = 1
		SetNum(it, "checksTotal", total)
	}
	passed := Clamp(Num(it, "checksPassed"), 0, total)
	SetNum(it, "checksPassed", passed)
	risk := (1 - passed/total) * 80
	if strings.Contains(strings.ToLower(Str(it, "version")), "canary") {
		risk += 10
	}
	risk = Clamp(risk, 0, 100)
	SetNum(it, "riskScore", Round(risk, 1))
	it.Score = Round(risk, 1)
	phase := Str(it, "phase")
	switch phase {
	case "APPROVED", "BLOCKED":
		it.Status = phase
	default:
		switch {
		case risk > 60:
			it.Status = "BLOCK"
		case risk > 30:
			it.Status = "REVIEW"
		default:
			it.Status = "ALLOW"
		}
	}
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "approve":
		SetStr(it, "phase", "APPROVED")
		return "deployment approved", nil
	case "block":
		SetStr(it, "phase", "BLOCKED")
		return "deployment blocked", nil
	case "rerun_checks":
		SetNum(it, "checksPassed", Num(it, "checksTotal"))
		SetStr(it, "phase", "")
		return "checks re-run", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	total := Num(it, "checksTotal")
	SetNum(it, "checksPassed", Clamp(Num(it, "checksPassed")+(rand.Float64()-0.5)*4, 0, total))
	if rand.Float64() < 0.2 {
		SetStr(it, "phase", "")
	}
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	risk := 0.0
	for _, it := range items {
		counts[it.Status]++
		risk += Num(&it, "riskScore")
	}
	for k, v := range counts {
		out[k] = v
	}
	if len(items) > 0 {
		out["avgRiskScore"] = Round(risk/float64(len(items)), 1)
	}
	return out
}
