package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseRules(t *testing.T) {
	input := "# cron prompt routes\ncron/daily = daily-report\ncron/retry = retry-audit\n\nchat = chat-handler\n"
	rules, err := ParseRules(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseRules returned error: %v", err)
	}
	tests := []struct {
		prefix  string
		handler string
	}{
		{"chat", "chat-handler"},
		{"cron/daily", "daily-report"},
		{"cron/retry", "retry-audit"},
	}
	if len(rules) != len(tests) {
		t.Fatalf("got %d rules, want %d", len(rules), len(tests))
	}
	for i, tc := range tests {
		if rules[i].Prefix != tc.prefix || rules[i].Handler != tc.handler {
			t.Errorf("rule %d = %+v, want prefix=%q handler=%q", i, rules[i], tc.prefix, tc.handler)
		}
	}
}

func TestParseRulesRejectsMalformedLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"missing equals", "cron/daily\n"},
		{"empty prefix", " = daily-report\n"},
		{"empty handler", "cron/daily = \n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseRules(strings.NewReader(tc.input)); err == nil {
				t.Fatal("ParseRules accepted malformed input")
			}
		})
	}
}

func TestRouteLongestPrefix(t *testing.T) {
	rules := []Rule{
		{Prefix: "cron", Handler: "cron-handler"},
		{Prefix: "cron/retry", Handler: "retry-audit"},
		{Prefix: "chat", Handler: "chat-handler"},
	}
	var logs []string
	router := NewRouter(rules, func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	})
	tests := []struct {
		name        string
		prompt      string
		wantHandler string
		wantPrefix  string
		wantMatched bool
	}{
		{"longest prefix", "cron/retry failed job 421", "retry-audit", "cron/retry", true},
		{"shorter prefix", "cron/daily summarize failures", "cron-handler", "cron", true},
		{"other branch", "chat hello", "chat-handler", "chat", true},
		{"no match", "summarize failures", "", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := router.Route(tc.prompt)
			if got.Handler != tc.wantHandler || got.Prefix != tc.wantPrefix || got.Matched != tc.wantMatched {
				t.Fatalf("Route(%q) = %+v, want handler=%q prefix=%q matched=%v", tc.prompt, got, tc.wantHandler, tc.wantPrefix, tc.wantMatched)
			}
		})
	}
	if len(logs) != len(tests) {
		t.Fatalf("got %d log entries, want %d", len(logs), len(tests))
	}
	if !strings.Contains(logs[3], "handler=none") {
		t.Errorf("no-match log = %q", logs[3])
	}
}
