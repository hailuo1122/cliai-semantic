package app

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hailuo1122/cliai-semantic/internal/config"
	"github.com/hailuo1122/cliai-semantic/internal/feedback"
	"github.com/hailuo1122/cliai-semantic/internal/history"
	"github.com/hailuo1122/cliai-semantic/internal/predict"
	"github.com/hailuo1122/cliai-semantic/internal/project"
	"github.com/hailuo1122/cliai-semantic/internal/semantic"
)

const (
	predictorRefreshInterval = 2 * time.Second
	projectCacheTTL          = 3 * time.Second
)

type predictorServiceRequest struct {
	ID    uint64 `json:"id,omitempty"`
	Input string `json:"input"`
	CWD   string `json:"cwd,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

type predictorServiceResponse struct {
	ID          uint64              `json:"id,omitempty"`
	Suggestions []predict.Candidate `json:"suggestions,omitempty"`
	Error       string              `json:"error,omitempty"`
}

type predictorQueryService interface {
	Query(request predictorServiceRequest) ([]predict.Candidate, error)
}

type cachedProjectContext struct {
	ctx       project.Context
	updatedAt time.Time
}

type predictorService struct {
	mu              sync.Mutex
	cfg             *config.Config
	engine          *predict.Predictor
	semanticManager *semantic.Manager
	cachePath       string
	feedbackPath    string
	history         []history.Entry
	feedbackItems   []feedback.Entry
	projectCache    map[string]cachedProjectContext
	defaultLimit    int
	shell           string
	lastRefresh     time.Time
}

func runPredictor(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "serve" {
		fmt.Fprintln(stderr, "usage: cliai predictor serve [--limit 8] [--shell powershell]")
		return 1
	}

	fs := flag.NewFlagSet("predictor serve", flag.ContinueOnError)
	fs.SetOutput(stderr)

	limit := fs.Int("limit", 8, "default number of suggestions to return")
	shell := fs.String("shell", "", "shell type (defaults to configured shell)")
	if err := fs.Parse(args[1:]); err != nil {
		return 1
	}

	service, err := newPredictorService(*limit, *shell)
	if err != nil {
		fmt.Fprintf(stderr, "start predictor service: %v\n", err)
		return 1
	}

	return runPredictorStream(service, os.Stdin, stdout, stderr)
}

func runPredictorStream(service predictorQueryService, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	writer := bufio.NewWriter(stdout)
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var request predictorServiceRequest
		if err := json.Unmarshal([]byte(line), &request); err != nil {
			_ = encoder.Encode(predictorServiceResponse{Error: fmt.Sprintf("decode request: %v", err)})
			_ = writer.Flush()
			continue
		}

		suggestions, queryErr := service.Query(request)
		response := predictorServiceResponse{ID: request.ID, Suggestions: suggestions}
		if queryErr != nil {
			response.Error = queryErr.Error()
		}

		if err := encoder.Encode(response); err != nil {
			fmt.Fprintf(stderr, "write predictor response: %v\n", err)
			return 1
		}
		if err := writer.Flush(); err != nil {
			fmt.Fprintf(stderr, "flush predictor response: %v\n", err)
			return 1
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "read predictor request: %v\n", err)
		return 1
	}
	return 0
}

func newPredictorService(limit int, shell string) (*predictorService, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	cachePath, err := config.HistoryCachePath()
	if err != nil {
		return nil, err
	}

	feedbackPath, err := config.FeedbackPath()
	if err != nil {
		return nil, err
	}

	resolvedShell := strings.TrimSpace(shell)
	if resolvedShell == "" {
		resolvedShell = cfg.Shell
	}

	service := &predictorService{
		cfg:          cfg,
		engine:       predict.New(),
		cachePath:    cachePath,
		feedbackPath: feedbackPath,
		projectCache: map[string]cachedProjectContext{},
		defaultLimit: limit,
		shell:        normalizeShell(resolvedShell),
	}

	if err := service.refreshLocked(); err != nil {
		return nil, err
	}
	return service, nil
}

func (s *predictorService) Query(request predictorServiceRequest) ([]predict.Candidate, error) {
	input := strings.TrimSpace(request.Input)
	if input == "" {
		return nil, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if time.Since(s.lastRefresh) >= predictorRefreshInterval {
		if err := s.refreshLocked(); err != nil {
			return nil, err
		}
	}

	cwd := strings.TrimSpace(request.CWD)
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	projectCtx, err := s.detectProjectLocked(cwd)
	if err != nil {
		return nil, fmt.Errorf("detect project context: %w", err)
	}

	limit := request.Limit
	if limit <= 0 {
		limit = s.defaultLimit
	}

	semanticEnabled := s.cfg != nil && s.cfg.Semantic.Enabled && s.cfg.Semantic.RealtimeEnabled
	var threshold float64
	if s.cfg != nil {
		threshold = s.cfg.Semantic.Threshold
	}
	if semanticEnabled && s.semanticManager == nil {
		semCachePath, _ := config.SemanticCachePath()
		s.semanticManager = semantic.NewManager(semantic.Options{
			ModelPath:   s.cfg.Semantic.ModelPath,
			ModelSHA256: s.cfg.Semantic.ModelSHA256,
			CachePath:   semCachePath,
			Threshold:   threshold,
		})
	}

	candidates := s.engine.Predict(predict.Request{
		Query:             input,
		CWD:               cwd,
		Shell:             s.shell,
		Limit:             limit,
		Project:           projectCtx,
		FeedbackBonuses:   feedback.CommandBonuses(input, s.feedbackItems),
		SemanticEnabled:   semanticEnabled,
		SemanticThreshold: threshold,
		SemanticManager:   s.semanticManager,
	}, s.history)
	return candidates, nil
}

func (s *predictorService) detectProjectLocked(cwd string) (project.Context, error) {
	if s.projectCache == nil {
		s.projectCache = map[string]cachedProjectContext{}
	}
	if cached, ok := s.projectCache[cwd]; ok && time.Since(cached.updatedAt) < projectCacheTTL {
		return cached.ctx, nil
	}
	ctx, err := project.Detect(cwd)
	if err != nil {
		return project.Context{}, err
	}
	if len(s.projectCache) >= 32 {
		s.projectCache = map[string]cachedProjectContext{}
	}
	s.projectCache[cwd] = cachedProjectContext{
		ctx:       ctx,
		updatedAt: time.Now(),
	}
	return ctx, nil
}

func (s *predictorService) refreshLocked() error {
	cfg, err := config.Load()
	if err == nil {
		s.cfg = cfg
	}

	cached, err := history.LoadCache(s.cachePath)
	if err != nil {
		return fmt.Errorf("load cached history: %w", err)
	}

	var live []history.Entry
	if s.cfg != nil && s.cfg.HistoryPath != "" {
		liveShell := s.shell
		historyPath := s.cfg.HistoryPath
		if liveShell != normalizeShell(s.cfg.Shell) {
			if defaultPath := config.DefaultHistoryPath(liveShell); defaultPath != "" && s.cfg.HistoryPath == config.DefaultHistoryPath(s.cfg.Shell) {
				historyPath = defaultPath
			}
		}
		live, err = history.Import(historyPath, liveShell, s.cfg.Local.MaxHistory)
		if err != nil && !os.IsNotExist(err) {
			live = nil
		}
	}

	feedbackItems, err := feedback.Load(s.feedbackPath)
	if err != nil {
		return fmt.Errorf("load feedback: %w", err)
	}

	s.history = history.Merge(cached, live)
	s.feedbackItems = feedbackItems
	s.lastRefresh = time.Now()
	return nil
}
