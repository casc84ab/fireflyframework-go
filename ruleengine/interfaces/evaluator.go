package ruleengineinterfaces

import (
	"context"

	models "github.com/fireflyframework/fireflyframework-go/ruleengine/models"
)

// Verdict is the result of evaluating a [models.RuleSet] against a fact.
type Verdict struct {
	Matched []string        // ids of rules whose Logic evaluated true
	Actions []models.Action // actions emitted, in priority order
}

// Evaluator is the rule-engine port.
type Evaluator interface {
	Evaluate(ctx context.Context, set models.RuleSet, fact map[string]any) (Verdict, error)
}
