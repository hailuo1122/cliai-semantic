package predict

import (
	"strings"

	"github.com/hailuo1122/cliai-semantic/internal/project"
)

type CommandFamily string

const CommandFamilyUnknown CommandFamily = ""

type GateDecision struct {
	Allowed bool
	Reason  string
}

func candidateEligibility(query string, command string, source string, ctx project.Context) GateDecision {
	_ = ctx
	if isHistorySource(source) && (looksLikeBareURLCandidate(command) || looksLikeConcatenatedCommandCandidate(command) || looksLikeCommandOutputCandidate(command)) {
		switch {
		case looksLikeBareURLCandidate(command):
			return GateDecision{Allowed: false, Reason: "rejected by gate: bare URL history entry"}
		case looksLikeConcatenatedCommandCandidate(command):
			return GateDecision{Allowed: false, Reason: "rejected by gate: concatenated command history entry"}
		default:
			return GateDecision{Allowed: false, Reason: "rejected by gate: looks like shell output text"}
		}
	}

	// Direction gate: a command that is individually safe can still be the exact
	// opposite of what the user asked for (extract vs compress, list vs stop).
	// Those are the most damaging suggestions because they carry risk=safe and get
	// accepted with a single keypress, so they must never survive into the list.
	if conflict, reason := directionConflict(query, command); conflict {
		return GateDecision{Allowed: false, Reason: reason}
	}

	family := queryCommandFamily(query)
	subverb := querySubverbPrefix(query)
	if family == CommandFamilyUnknown || subverb == "" {
		return GateDecision{Allowed: true}
	}

	seenFamily := false
	for _, pattern := range extractCommandPatterns(command) {
		if CommandFamily(pattern.family) != family {
			continue
		}
		seenFamily = true
		if commandVerbMatches(subverb, pattern.verb) {
			return GateDecision{Allowed: true}
		}
	}
	if seenFamily {
		// Allow semantic typo recovery on mistyped subcommands (e.g. "git staus" -> "git status")
		// while preserving strict family gating for valid prefixes ("git st" must not match "git clone").
		if (source == "semantic" || strings.Contains(source, "+semantic")) && isLikelySubverbTypo(subverb, command, family) {
			return GateDecision{Allowed: true}
		}
		return GateDecision{Allowed: false, Reason: "rejected by gate: subcommand mismatch for explicit command prefix"}
	}
	return GateDecision{Allowed: false, Reason: "rejected by gate: command family mismatch for explicit command prefix"}
}

func isLikelySubverbTypo(subverb string, command string, family CommandFamily) bool {
	if len(subverb) < 4 {
		return false
	}
	for _, pattern := range extractCommandPatterns(command) {
		if CommandFamily(pattern.family) != family || len(pattern.verb) < 4 {
			continue
		}
		if subverbEditDistance(subverb, pattern.verb) <= 2 {
			return true
		}
	}
	return false
}

func subverbEditDistance(a, b string) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev2 := make([]int, lb+1)
	prev1 := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev1[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			m := prev1[j] + 1
			if curr[j-1]+1 < m {
				m = curr[j-1] + 1
			}
			if prev1[j-1]+cost < m {
				m = prev1[j-1] + cost
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if prev2[j-2]+1 < m {
					m = prev2[j-2] + 1
				}
			}
			curr[j] = m
		}
		copy(prev2, prev1)
		copy(prev1, curr)
	}
	return prev1[lb]
}

func commandFamily(command string) CommandFamily {
	patterns := extractCommandPatterns(command)
	if len(patterns) == 0 {
		return CommandFamilyUnknown
	}
	return CommandFamily(patterns[0].family)
}

func queryCommandFamily(query string) CommandFamily {
	pattern, ok := parseExplicitCommandPattern(query)
	if !ok {
		return CommandFamilyUnknown
	}
	return CommandFamily(pattern.family)
}

func commandSubverb(command string) string {
	patterns := extractCommandPatterns(command)
	if len(patterns) == 0 {
		return ""
	}
	return patterns[0].verb
}

func querySubverbPrefix(query string) string {
	pattern, ok := parseExplicitCommandPattern(query)
	if !ok {
		return ""
	}
	return pattern.verb
}

func extractCommandPatterns(command string) []commandPattern {
	segments := splitCommandSegments(command)
	patterns := make([]commandPattern, 0, len(segments))
	for _, segment := range segments {
		pattern, ok := parseCommandPattern(segment)
		if ok {
			patterns = append(patterns, pattern)
		}
	}
	return patterns
}

func splitCommandSegments(command string) []string {
	replacer := strings.NewReplacer("&&", ";", "||", ";", "|", ";")
	normalized := replacer.Replace(command)
	parts := strings.Split(normalized, ";")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			segments = append(segments, part)
		}
	}
	return segments
}

func looksLikeBareURLCandidate(command string) bool {
	trimmed := strings.Trim(strings.TrimSpace(command), "\"'`")
	return (strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://")) &&
		!strings.ContainsAny(trimmed, " \t")
}

func looksLikeConcatenatedCommandCandidate(command string) bool {
	lower := strings.ToLower(strings.TrimSpace(command))
	for _, phrase := range []string{
		"winget install",
		"brew install",
		"apt install",
		"dnf install",
		"pacman -s",
		"cliai predict",
		"npm install",
		"pnpm install",
		"npm run",
		"go install",
		"git clone",
	} {
		first := strings.Index(lower, phrase)
		if first < 0 {
			continue
		}
		second := strings.Index(lower[first+len(phrase):], phrase)
		if second < 0 {
			continue
		}
		second += first + len(phrase)
		if second == 0 || lower[second-1] == ' ' || lower[second-1] == ';' || lower[second-1] == '|' || lower[second-1] == '&' {
			continue
		}
		return true
	}
	return false
}

func looksLikeCommandOutputCandidate(command string) bool {
	trimmed := strings.TrimSpace(command)
	if trimmed == "" || commandStartsWithKnownFamily(trimmed) || looksLikeBareURLCandidate(trimmed) {
		return false
	}
	if containsHan(trimmed) && !strings.ContainsAny(trimmed, "/\\-_.") {
		return true
	}
	if strings.HasPrefix(trimmed, "✅") || strings.HasPrefix(trimmed, "❌") || strings.HasPrefix(trimmed, "⚠") {
		return true
	}
	return strings.Contains(trimmed, "安装完成") || strings.Contains(trimmed, "重新打开") || strings.Contains(trimmed, "->")
}

func isHistorySource(source string) bool {
	return source == "history" || strings.HasSuffix(source, "-history")
}

func commandStartsWithKnownFamily(command string) bool {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(command)))
	if len(fields) == 0 {
		return false
	}
	return isKnownCommandFamily(fields[0])
}

// directionConflict rejects candidates whose meaning is inverted relative to the
// user's request even though the command itself is harmless.
func directionConflict(query string, command string) (bool, string) {
	query = normalize(query)
	command = normalize(command)
	if query == "" || command == "" {
		return false, ""
	}

	if want := archiveDirection(query); want != 0 {
		if got := commandArchiveDirection(command); got != 0 && got != want {
			return true, "rejected by gate: archive direction mismatch (compress vs extract)"
		}
	}

	if dockerDirectionConflict(query, command) {
		return true, "rejected by gate: docker action direction mismatch (list vs stop/remove)"
	}

	return false, ""
}

// archiveDirection returns +1 for "create an archive", -1 for "extract an
// archive", and 0 when the query says nothing about archives.
func archiveDirection(query string) int {
	// Decompress must be checked first: "解压缩" contains "压缩".
	if containsAny(query, "解压", "解压缩", "untar", "unzip", "extract", "展开压缩包") {
		return -1
	}
	if containsAny(query, "压缩", "打包", "归档", "compress", "pack", "tar gz", "tar.gz") {
		return 1
	}
	return 0
}

func commandArchiveDirection(command string) int {
	switch {
	case strings.HasPrefix(command, "tar "):
		flags := command[len("tar "):]
		flags = strings.Fields(flags)[0]
		if strings.Contains(flags, "c") {
			return 1
		}
		if strings.Contains(flags, "x") {
			return -1
		}
	case strings.HasPrefix(command, "unzip"):
		return -1
	case strings.HasPrefix(command, "zip "):
		return 1
	}
	return 0
}

func dockerDirectionConflict(query string, command string) bool {
	wantsStop := containsAny(query, "停", "关掉", "停止", "stop", "kill")
	wantsList := containsAny(query, "有哪些", "列表", "正在跑", "在跑", "list")

	isStopOrRemove := strings.HasPrefix(command, "docker stop") ||
		strings.HasPrefix(command, "docker rm") ||
		strings.HasPrefix(command, "docker rmi")
	isListing := command == "docker ps" || command == "docker images"

	if wantsStop && isListing {
		return true
	}
	if wantsList && !wantsStop && isStopOrRemove {
		return true
	}
	return false
}
