package dsl

import (
	"strings"

	"github.com/bazelbuild/bazel-gazelle/rule"
)

// blockKinds maps DSL block keywords to Bazel rule kinds.
var blockKinds = map[string]string{
	"lib": "cc_library",
	"bin": "cc_binary",
}

// allowedAttrs lists which DSL attributes are valid for each rule kind.
var allowedAttrs = map[string]map[string]bool{
	"cc_library": {"srcs": true, "hdrs": true},
	"cc_binary":  {"srcs": true, "deps": true},
}

func ParseDSL(s string) []*rule.Rule {
	// maybe file should be readed with buffer (because the it can be quite big!)
	lines := strings.Split(s, "\n")

	var outRules []*rule.Rule
	var currentRule *rule.Rule

	for _, line := range lines {
		// Remove spaces!
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// keyword = firts before " "
		// rest = everything after " "
		keyword, rest, _ := strings.Cut(line, " ")

		// Block header
		if strings.HasSuffix(line, ":") {
			currentRule = NewBlockRule(keyword, rest)
			if currentRule != nil {
				outRules = append(outRules, currentRule)
			}
		} else {
			// Attribute line
			addAttribute(currentRule, keyword, rest)
		}

	}

	return outRules
}

func NewBlockRule(keyword, rest string) *rule.Rule {
	ruleKind, err := blockKinds[keyword]
	if !err {
		return nil
	}
	name := strings.TrimSuffix(rest, ":")
	r := rule.NewRule(ruleKind, name)

	return r
}

func addAttribute(r *rule.Rule, attr, rest string) {
	if r == nil || !allowedAttrs[r.Kind()][attr] {
		return
	}

	values := strings.Fields(rest)
	if attr == "deps" {
		for i := range values {
			values[i] = ":" + values[i]
		}
	}
	r.SetAttr(attr, values)
}
