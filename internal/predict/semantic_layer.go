package predict

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/hailuo1122/cliai-semantic/internal/config"
	"github.com/hailuo1122/cliai-semantic/internal/history"
	"github.com/hailuo1122/cliai-semantic/internal/project"
	"github.com/hailuo1122/cliai-semantic/internal/semantic"
)

// ScoreBreakdown exposes transparent score components for --debug inspection.
type ScoreBreakdown struct {
	Rule          float64 `json:"rule"`
	Semantic      float64 `json:"semantic,omitempty"`
	Similarity    float64 `json:"similarity,omitempty"`
	UsageFeedback float64 `json:"usage_feedback,omitempty"`
}

// SemanticDebugReport summarizes whether and how the local semantic layer ran.
type SemanticDebugReport struct {
	Enabled      bool    `json:"enabled"`
	Triggered    bool    `json:"triggered"`
	SkipReason   string  `json:"skip_reason,omitempty"`
	Backend      string  `json:"backend,omitempty"`
	ModelID      string  `json:"model_id,omitempty"`
	Threshold    float64 `json:"threshold,omitempty"`
	LoadMs       float64 `json:"load_ms,omitempty"`
	QueryEmbedMs float64 `json:"query_embed_ms,omitempty"`
	CacheHits    int     `json:"cache_hits,omitempty"`
	CacheMisses  int     `json:"cache_misses,omitempty"`
	FallbackNote string  `json:"fallback_note,omitempty"`
}

// SemanticDocuments returns the pre-existing catalog + history documents to
// precompute/sync into the local embedding cache (never generates new commands).
func SemanticDocuments(builtins []CommandSpec, entries []history.Entry) []semantic.Document {
	docs := make([]semantic.Document, 0, len(builtins)+len(entries))
	seen := make(map[string]struct{}, len(builtins)+len(entries))

	for _, spec := range builtins {
		cmd := strings.TrimSpace(spec.Command)
		if cmd == "" {
			continue
		}
		if _, ok := seen[cmd]; ok {
			continue
		}
		seen[cmd] = struct{}{}
		docs = append(docs, semantic.Document{
			Key:  "builtin:" + cmd,
			Text: buildBuiltinDocumentText(spec),
		})
	}
	for _, entry := range entries {
		cmd := strings.TrimSpace(entry.Command)
		if cmd == "" {
			continue
		}
		if _, ok := seen[cmd]; ok {
			continue
		}
		seen[cmd] = struct{}{}
		docs = append(docs, semantic.Document{
			Key:  "history:" + cmd,
			Text: buildHistoryDocumentText(cmd),
		})
	}
	return docs
}

func buildBuiltinDocumentText(spec CommandSpec) string {
	var parts []string
	parts = append(parts, spec.Command)
	if spec.Description != "" {
		parts = append(parts, spec.Description)
	}
	if len(spec.Keywords) > 0 {
		parts = append(parts, strings.Join(spec.Keywords, " "))
	}
	return strings.Join(parts, " ")
}

func buildHistoryDocumentText(command string) string {
	return strings.TrimSpace(command)
}

// buildSemanticQuery enriches the query strictly with lightweight local metadata
// (only keeping query clean for pure concept cosine alignment while applying
// project/git context as explicit transparent bonus terms).
func buildSemanticQuery(query string, _ project.Context) string {
	return strings.TrimSpace(query)
}

// isHighConfidenceRuleHit enforces the rule-first architecture: when an explicit
// command prefix or a high-confidence rule template already matched cleanly,
// return immediately without touching the semantic layer.
func isHighConfidenceRuleHit(query string, intent Intent, candidates map[string]Candidate) (bool, string) {
	if len(candidates) == 0 {
		return false, ""
	}
	topScore := 0.0
	topSource := ""
	for _, cand := range candidates {
		if cand.Score > topScore {
			topScore = cand.Score
			topSource = cand.Source
		}
	}

	// Strong rule template / context hit (e.g. install, read file, run tests, go build).
	if (topSource == "template" || topSource == "context") && topScore >= 115 {
		return true, "high_confidence_rule_template"
	}

	// Strong explicit command prefix match (e.g. "git st", "docker ps") where top candidate
	// starts with the normalized query (rules out typos like "git staus" or "doker ps").
	normQuery := normalize(query)
	if normQuery != "" && !containsHan(query) {
		for _, cand := range candidates {
			if cand.Score >= 95 && strings.HasPrefix(normalize(cand.Command), normQuery) {
				return true, "high_confidence_prefix_match"
			}
		}
	}

	// Known intent with strong match.
	if intent.Kind != IntentUnknown && topScore >= 104 {
		return true, "high_confidence_intent_hit"
	}

	return false, ""
}

func (p *Predictor) applySemanticLayer(
	req Request,
	query string,
	shell string,
	intent Intent,
	entries []history.Entry,
	candidates map[string]Candidate,
	add func(Candidate),
	debugReport *DebugReport,
) {
	threshold := req.SemanticThreshold
	if threshold <= 0 {
		threshold = config.DefaultSemanticThreshold
	}
	debugReport.Semantic = SemanticDebugReport{
		Enabled:   req.SemanticEnabled,
		Threshold: threshold,
	}

	if !req.SemanticEnabled || query == "" {
		debugReport.Semantic.SkipReason = "disabled_or_empty_query"
		return
	}

	if ok, reason := isHighConfidenceRuleHit(query, intent, candidates); ok {
		debugReport.Semantic.SkipReason = reason
		return
	}

	mgr := req.SemanticManager
	if mgr == nil {
		mgr = p.semantic
	}
	if mgr == nil {
		mgr = semantic.NewManager(semantic.Options{Threshold: threshold})
		p.semantic = mgr
	}

	semanticQuery := buildSemanticQuery(query, req.Project)
	embedStart := time.Now()
	queryVec, loadReport, err := mgr.EmbedQuery(semanticQuery)
	embedDur := time.Since(embedStart)
	if err != nil {
		debugReport.Semantic.SkipReason = fmt.Sprintf("semantic_error: %v", err)
		return
	}

	debugReport.Semantic.Triggered = true
	debugReport.Semantic.Backend = loadReport.Backend
	debugReport.Semantic.ModelID = loadReport.ModelID
	debugReport.Semantic.LoadMs = float64(loadReport.LoadDuration.Microseconds()) / 1000.0
	debugReport.Semantic.QueryEmbedMs = float64(embedDur.Microseconds()) / 1000.0
	debugReport.Semantic.FallbackNote = loadReport.FallbackNote

	// Evaluate existing built-in catalog items only (never synthesize commands).
	for _, spec := range p.builtins {
		if !isShellCompatible(spec.Command, shell) {
			continue
		}
		doc := semantic.Document{
			Key:  "builtin:" + spec.Command,
			Text: buildBuiltinDocumentText(spec),
		}
		vec, hit, err := mgr.LookupOrEmbed(doc)
		if err != nil {
			continue
		}
		if hit {
			debugReport.Semantic.CacheHits++
		} else {
			debugReport.Semantic.CacheMisses++
		}

		sim := semantic.CosineSimilarity(queryVec, vec)
		if sim < threshold {
			if req.Debug && sim >= threshold-0.12 {
				debugReport.Rejected = append(debugReport.Rejected, RejectedCandidate{
					Command: spec.Command,
					Source:  "semantic",
					Score:   sim,
					Reason:  fmt.Sprintf("below semantic threshold (sim=%.2f < %.2f)", sim, threshold),
				})
			}
			continue
		}

		semScore := scaleSemanticScore(sim, threshold)
		projBonus := projectTypeBonus(spec.ProjectTypes, req.Project.ProjectTypes) * 1.5
		gitBonus := gitStateSemanticBonus(query, spec.Command, req.Project)
		usageFeedback := req.FeedbackBonuses[spec.Command]
		ruleBase := 0.0
		if existing, ok := candidates[spec.Command]; ok {
			ruleBase = existing.Breakdown.Rule
		}
		total := ruleBase + semScore + projBonus + gitBonus + usageFeedback + 10

		add(Candidate{
			Command: spec.Command,
			Reason:  spec.Description,
			Source:  "semantic",
			Score:   total,
			Risk:    riskLevel(spec.Command), // Strictly rule-based risk; semantic layer never downgrades.
			Details: []string{fmt.Sprintf("semantic match (sim=%.2f)", sim)},
			Breakdown: ScoreBreakdown{
				Rule:          ruleBase + projBonus + gitBonus,
				Semantic:      semScore,
				Similarity:    sim,
				UsageFeedback: usageFeedback,
			},
		})
	}

	// Evaluate existing sanitized history commands (capped for bounded latency).
	const maxSemanticHistory = 400
	limit := len(entries)
	if limit > maxSemanticHistory {
		limit = maxSemanticHistory
	}
	for i := 0; i < limit; i++ {
		entry := entries[i]
		cmd := strings.TrimSpace(entry.Command)
		if cmd == "" || looksLikeGeneratedHistoryNoise(cmd) {
			continue
		}
		if looksLikeBareURLCandidate(cmd) || looksLikeConcatenatedCommandCandidate(cmd) || looksLikeCommandOutputCandidate(cmd) {
			continue
		}

		doc := semantic.Document{
			Key:  "history:" + cmd,
			Text: buildHistoryDocumentText(cmd),
		}
		vec, hit, err := mgr.LookupOrEmbed(doc)
		if err != nil {
			continue
		}
		if hit {
			debugReport.Semantic.CacheHits++
		} else {
			debugReport.Semantic.CacheMisses++
		}

		sim := semantic.CosineSimilarity(queryVec, vec)
		if sim < threshold {
			continue
		}

		semScore := scaleSemanticScore(sim, threshold)
		// If semantic match came purely from noisy/unrelated non-command history (e.g. wrapper scripts),
		// prefer clean builtins & project-aligned commands slightly.
		usage := math.Log(float64(max(1, entry.Count))+1)*4 + recencyScore(entry)*0.5 + req.FeedbackBonuses[cmd]
		projBonus := projectCommandBonus(cmd, req.Project.ProjectTypes) * 1.5
		ruleBase := 0.0
		if existing, ok := candidates[cmd]; ok {
			ruleBase = existing.Breakdown.Rule
		}
		total := ruleBase + semScore + usage + projBonus - commandLengthPenalty(cmd) - commandComplexityPenalty(cmd)

		add(Candidate{
			Command: cmd,
			Reason:  fmt.Sprintf("semantic history hit, used %d times", entry.Count),
			Source:  entry.Source + "+semantic",
			Score:   total,
			Risk:    riskLevel(cmd), // Strictly rule-based risk; semantic layer never downgrades.
			Details: []string{fmt.Sprintf("semantic match (sim=%.2f)", sim)},
			Breakdown: ScoreBreakdown{
				Rule:          ruleBase + projBonus,
				Semantic:      semScore,
				Similarity:    sim,
				UsageFeedback: usage,
			},
		})
	}

	if err := mgr.PersistCache(); err != nil && req.Debug {
		debugReport.Semantic.FallbackNote = strings.TrimSpace(debugReport.Semantic.FallbackNote + "; persist cache failed: " + err.Error())
	}
}

// scaleSemanticScore maps cosine similarity in [threshold, 1.0] to [32, 108],
// strong enough to recover missed queries while never overriding strong exact rules (>120).
func scaleSemanticScore(sim float64, threshold float64) float64 {
	if sim <= threshold {
		return 0
	}
	span := 1.0 - threshold
	if span < 0.05 {
		span = 0.05
	}
	ratio := (sim - threshold) / span
	if ratio > 1 {
		ratio = 1
	}
	return 32 + ratio*76
}

// gitStateSemanticBonus gives a modest contextual nudge when git metadata
// (dirty/untracked counts, never file contents) directly corroborates a candidate.
func gitStateSemanticBonus(query string, command string, ctx project.Context) float64 {
	if !ctx.IsGitRepo {
		return 0
	}
	lowerCmd := strings.ToLower(command)
	lowerQ := strings.ToLower(query)
	if ctx.Git.Dirty {
		if strings.Contains(lowerCmd, "git add -a && git commit") && containsAny(lowerQ, "提交", "commit", "刚改") {
			return 18
		}
		if strings.HasPrefix(lowerCmd, "git diff") && containsAny(lowerQ, "改了", "改动", "变更", "diff", "changed") {
			return 14
		}
	}
	if ctx.Git.UntrackedCount > 0 && strings.HasPrefix(lowerCmd, "git clean -fdn") && containsAny(lowerQ, "清理", "未跟踪", "临时", "untracked") {
		return 14
	}
	return 0
}
