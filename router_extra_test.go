package main

import (
	"strings"
	"testing"
)

func TestParseRulesDuplicateLastWins(t *testing.T) {
	rules, err := ParseRules(strings.NewReader("cron = first\ncron = second\n"))
	if err != nil {
		t.Fatalf("ParseRules returned error: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("got %d rules, want 1", len(rules))
	}
	if rules[0].Handler != "second" {
		t.Fatalf("handler = %q, want second", rules[0].Handler)
	}
}
