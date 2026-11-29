// Package maingo edits cmd/main.go as text.
package maingo

import "strings"

// InsertBefore inserts line before content[idx:], the start of a marker line.
//
// A setup block (several lines) stays separated by a blank line. A one-line
// call that repeats the call just above it — app.Use(...) after app.Use(...),
// x.RegisterWithPanel(panel) after y.RegisterWithPanel(panel) — joins that
// group instead of getting a blank line of its own.
func InsertBefore(content string, idx int, line string) string {
	before, after := content[:idx], content[idx:]
	if !strings.Contains(strings.TrimSpace(line), "\n") && strings.HasSuffix(before, "\n\n") {
		trimmed := strings.TrimSuffix(before, "\n")
		prev := trimmed[strings.LastIndex(strings.TrimSuffix(trimmed, "\n"), "\n")+1:]
		if callName(prev) != "" && callName(prev) == callName(line) {
			return trimmed + line + "\n\n" + after
		}
	}
	return before + line + "\n\n" + after
}

// callName is the method a one-statement line calls: "Use" for
// "\tapp.Use(users.NewModule(appLogger))". Empty for anything else.
func callName(line string) string {
	s := strings.TrimSpace(line)
	open := strings.IndexByte(s, '(')
	if open <= 0 || !strings.HasSuffix(s, ")") || strings.Contains(s[:open], " ") || strings.Contains(s, ":=") {
		return ""
	}
	head := s[:open]
	if dot := strings.LastIndexByte(head, '.'); dot >= 0 {
		head = head[dot+1:]
	}
	return head
}
