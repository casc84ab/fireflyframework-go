package ruleenginecore

import (
	"context"
	"testing"

	models "github.com/fireflyframework/fireflyframework-go/ruleengine/models"
)

func TestEvaluatorAndOrNot(t *testing.T) {
	cond := func(path string, op models.Op, v any) models.Logic {
		return models.Logic{Cond: &models.Condition{Path: path, Op: op, Value: v}}
	}
	rs := models.RuleSet{
		Rules: []models.Rule{
			{
				ID:       "premium",
				Priority: 10,
				When: models.Logic{All: []models.Logic{
					cond("user.age", models.Gte, 18.0),
					cond("user.country", models.In, []any{"ES", "FR"}),
				}},
				Then: []models.Action{{Type: "tag", Params: map[string]any{"name": "premium"}}},
			},
			{
				ID:       "vip",
				Priority: 5,
				When: models.Logic{Any: []models.Logic{
					cond("user.spend", models.Gt, 1000.0),
					cond("user.referral", models.IsNotNull, nil),
				}},
				Then: []models.Action{{Type: "tag", Params: map[string]any{"name": "vip"}}},
			},
		},
	}
	fact := map[string]any{
		"user": map[string]any{
			"age":      30,
			"country":  "ES",
			"spend":    500,
			"referral": "abc",
		},
	}
	v, err := New().Evaluate(context.Background(), rs, fact)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Matched) != 2 || v.Matched[0] != "premium" {
		t.Fatalf("matched: %v", v.Matched)
	}
}

func TestEvaluatorRegexAndStrings(t *testing.T) {
	rs := models.RuleSet{Rules: []models.Rule{{
		ID:   "email-corp",
		When: models.Logic{Cond: &models.Condition{Path: "email", Op: models.Matches, Value: `^.+@corp\.com$`}},
	}}}
	fact := map[string]any{"email": "alice@corp.com"}
	v, err := New().Evaluate(context.Background(), rs, fact)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Matched) != 1 {
		t.Fatalf("matched: %v", v.Matched)
	}
}

func TestEvaluatorNot(t *testing.T) {
	rs := models.RuleSet{Rules: []models.Rule{{
		ID:   "not-premium",
		When: models.Logic{Not: &models.Logic{Cond: &models.Condition{Path: "tier", Op: models.Eq, Value: "premium"}}},
	}}}
	v, err := New().Evaluate(context.Background(), rs, map[string]any{"tier": "basic"})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Matched) != 1 {
		t.Fatalf("expected match: %+v", v)
	}
}
