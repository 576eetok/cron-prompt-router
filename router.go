package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Rule maps a prompt prefix to a named handler.
type Rule struct {
	Prefix  string
	Handler string
}

// Decision is the outcome of routing one prompt.
type Decision struct {
	Handler string
	Prefix  string
	Matched bool
}

// Router selects the longest matching prefix.
type Router struct {
	rules []Rule
	logf  func(string, ...any)
}

// NewRouter returns a router with rules sorted by descending prefix length.
func NewRouter(rules []Rule, logf func(string, ...any)) *Router {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	sorted := append([]Rule(nil), rules...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return len(sorted[i].Prefix) > len(sorted[j].Prefix)
	})
	return &Router{rules: sorted, logf: logf}
}

// ParseRules reads prefix=handler lines, skipping blanks and # comments.
func ParseRules(r io.Reader) ([]Rule, error) {
	scanner := bufio.NewScanner(r)
	seen := make(map[string]string)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		prefix, handler, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected prefix=handler", lineNo)
		}
		prefix = strings.TrimSpace(prefix)
		handler = strings.TrimSpace(handler)
		if prefix == "" || handler == "" {
			return nil, fmt.Errorf("line %d: empty prefix or handler", lineNo)
		}
		seen[prefix] = handler
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	rules := make([]Rule, 0, len(seen))
	for prefix, handler := range seen {
		rules = append(rules, Rule{Prefix: prefix, Handler: handler})
	}
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Prefix < rules[j].Prefix
	})
	return rules, nil
}

// Route selects the longest matching prefix and logs the decision.
func (r *Router) Route(prompt string) Decision {
	for _, rule := range r.rules {
		if strings.HasPrefix(prompt, rule.Prefix) {
			decision := Decision{Handler: rule.Handler, Prefix: rule.Prefix, Matched: true}
			r.logf("route handler=%s prefix=%q prompt_len=%d", decision.Handler, decision.Prefix, len(prompt))
			return decision
		}
	}
	r.logf("route handler=none prompt_len=%d", len(prompt))
	return Decision{}
}
