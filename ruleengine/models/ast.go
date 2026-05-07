package ruleenginemodels

// Op enumerates the predicate operators recognised by the rule DSL —
// kept identical to the Java/.NET ports so YAML rule files transfer
// across runtimes verbatim.
type Op string

const (
	Eq        Op = "eq"
	Ne        Op = "ne"
	Lt        Op = "lt"
	Lte       Op = "lte"
	Gt        Op = "gt"
	Gte       Op = "gte"
	In        Op = "in"
	NotIn     Op = "notIn"
	Contains  Op = "contains"
	StartsW   Op = "startsWith"
	EndsW     Op = "endsWith"
	Matches   Op = "matches" // regex
	IsNull    Op = "isNull"
	IsNotNull Op = "isNotNull"
)

// Condition is a single predicate against a fact path.
type Condition struct {
	Path  string `yaml:"path" json:"path"`
	Op    Op     `yaml:"op" json:"op"`
	Value any    `yaml:"value,omitempty" json:"value,omitempty"`
}

// Logic combines conditions via AND / OR / NOT.
type Logic struct {
	All  []Logic    `yaml:"all,omitempty" json:"all,omitempty"`
	Any  []Logic    `yaml:"any,omitempty" json:"any,omitempty"`
	Not  *Logic     `yaml:"not,omitempty" json:"not,omitempty"`
	Cond *Condition `yaml:"cond,omitempty" json:"cond,omitempty"`
}

// Action is the side-effect emitted when a rule's Logic evaluates true.
type Action struct {
	Type   string         `yaml:"type" json:"type"`
	Params map[string]any `yaml:"params,omitempty" json:"params,omitempty"`
}

// Rule is the top-level DSL document.
type Rule struct {
	ID          string   `yaml:"id" json:"id"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	Priority    int      `yaml:"priority,omitempty" json:"priority,omitempty"`
	When        Logic    `yaml:"when" json:"when"`
	Then        []Action `yaml:"then" json:"then"`
}

// RuleSet is a named collection of rules. Rules are evaluated in
// descending priority order (higher = first); ties broken by document
// order.
type RuleSet struct {
	Name    string `yaml:"name" json:"name"`
	Version string `yaml:"version,omitempty" json:"version,omitempty"`
	Rules   []Rule `yaml:"rules" json:"rules"`
}
