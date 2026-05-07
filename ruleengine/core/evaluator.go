package ruleenginecore

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"

	interfaces "github.com/fireflyframework/fireflyframework-go/ruleengine/interfaces"
	models "github.com/fireflyframework/fireflyframework-go/ruleengine/models"
)

// ErrUnknownOp is returned when a Condition uses an Op the evaluator
// does not implement.
var ErrUnknownOp = errors.New("ruleengine: unknown op")

// Evaluator is the default rule-engine implementation.
type Evaluator struct{}

// New returns a stateless Evaluator.
func New() *Evaluator { return &Evaluator{} }

// Evaluate implements [interfaces.Evaluator].
func (e *Evaluator) Evaluate(_ context.Context, set models.RuleSet, fact map[string]any) (interfaces.Verdict, error) {
	rules := append([]models.Rule(nil), set.Rules...)
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Priority > rules[j].Priority })

	v := interfaces.Verdict{}
	for _, r := range rules {
		ok, err := e.eval(r.When, fact)
		if err != nil {
			return v, fmt.Errorf("rule %q: %w", r.ID, err)
		}
		if ok {
			v.Matched = append(v.Matched, r.ID)
			v.Actions = append(v.Actions, r.Then...)
		}
	}
	return v, nil
}

func (e *Evaluator) eval(l models.Logic, fact map[string]any) (bool, error) {
	switch {
	case l.Cond != nil:
		return e.evalCond(*l.Cond, fact)
	case len(l.All) > 0:
		for _, sub := range l.All {
			ok, err := e.eval(sub, fact)
			if err != nil || !ok {
				return ok, err
			}
		}
		return true, nil
	case len(l.Any) > 0:
		for _, sub := range l.Any {
			ok, err := e.eval(sub, fact)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	case l.Not != nil:
		ok, err := e.eval(*l.Not, fact)
		return !ok, err
	default:
		// Empty logic block evaluates true (a rule with no When always fires).
		return true, nil
	}
}

func (e *Evaluator) evalCond(c models.Condition, fact map[string]any) (bool, error) {
	v := lookup(fact, c.Path)
	switch c.Op {
	case models.IsNull:
		return v == nil, nil
	case models.IsNotNull:
		return v != nil, nil
	case models.Eq:
		return reflect.DeepEqual(v, c.Value), nil
	case models.Ne:
		return !reflect.DeepEqual(v, c.Value), nil
	case models.Lt, models.Lte, models.Gt, models.Gte:
		return compareNum(v, c.Value, c.Op)
	case models.In:
		return inSlice(c.Value, v), nil
	case models.NotIn:
		return !inSlice(c.Value, v), nil
	case models.Contains:
		return strContains(v, c.Value), nil
	case models.StartsW:
		s, t := toString(v), toString(c.Value)
		return strings.HasPrefix(s, t), nil
	case models.EndsW:
		s, t := toString(v), toString(c.Value)
		return strings.HasSuffix(s, t), nil
	case models.Matches:
		re, err := regexp.Compile(toString(c.Value))
		if err != nil {
			return false, fmt.Errorf("matches: bad regex: %w", err)
		}
		return re.MatchString(toString(v)), nil
	}
	return false, fmt.Errorf("%w: %s", ErrUnknownOp, c.Op)
}

func lookup(fact map[string]any, path string) any {
	parts := strings.Split(path, ".")
	var cur any = fact
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

func compareNum(a, b any, op models.Op) (bool, error) {
	af, aok := toFloat(a)
	bf, bok := toFloat(b)
	if !aok || !bok {
		return false, fmt.Errorf("compare %s: non-numeric (%T vs %T)", op, a, b)
	}
	switch op {
	case models.Lt:
		return af < bf, nil
	case models.Lte:
		return af <= bf, nil
	case models.Gt:
		return af > bf, nil
	case models.Gte:
		return af >= bf, nil
	}
	return false, fmt.Errorf("%w: %s", ErrUnknownOp, op)
}

func strContains(haystack, needle any) bool {
	s, ok := haystack.(string)
	if !ok {
		// haystack might be []any
		if list, ok := haystack.([]any); ok {
			for _, v := range list {
				if reflect.DeepEqual(v, needle) {
					return true
				}
			}
		}
		return false
	}
	return strings.Contains(s, toString(needle))
}

func inSlice(set, v any) bool {
	switch s := set.(type) {
	case []any:
		for _, x := range s {
			if reflect.DeepEqual(x, v) {
				return true
			}
		}
	case []string:
		if vs, ok := v.(string); ok {
			for _, x := range s {
				if x == vs {
					return true
				}
			}
		}
	}
	return false
}
