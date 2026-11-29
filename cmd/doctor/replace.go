package doctor

import (
	"fmt"
	"strings"
)

// localReplaces returns the go.mod replace directives that point at a path on
// this machine ("module => path").
func localReplaces(goMod string) []string {
	var out []string
	inBlock := false
	for _, raw := range strings.Split(goMod, "\n") {
		line := strings.TrimSpace(raw)
		if i := strings.Index(line, "//"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		switch {
		case line == "replace (":
			inBlock = true
			continue
		case inBlock && line == ")":
			inBlock = false
			continue
		case strings.HasPrefix(line, "replace "):
			line = strings.TrimSpace(strings.TrimPrefix(line, "replace "))
		case !inBlock:
			continue
		}
		parts := strings.SplitN(line, "=>", 2)
		if len(parts) != 2 {
			continue
		}
		target := strings.Fields(parts[1])
		if len(target) == 0 || !isLocalPath(target[0]) {
			continue
		}
		module := strings.Fields(parts[0])
		if len(module) == 0 {
			continue
		}
		out = append(out, module[0]+" => "+target[0])
	}
	return out
}

func isLocalPath(p string) bool {
	return strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "/") ||
		p == "." || p == ".." || (len(p) > 2 && p[1] == ':' && (p[2] == '\\' || p[2] == '/'))
}

// checkLocalReplaces warns about replace directives that only resolve on this
// machine: the build passes here and fails in CI, Docker or on a teammate's.
func checkLocalReplaces(goMod string, hasWarnings *bool) {
	for _, r := range localReplaces(goMod) {
		checkWarn(fmt.Sprintf("go.mod replaces %s — a local path: builds in CI or Docker will fail; remove it before pushing", r))
		*hasWarnings = true
	}
}
