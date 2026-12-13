package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"software-studio/internal/behavior"
	"software-studio/internal/experiment"
	"software-studio/internal/model"
	"software-studio/internal/state"
	"software-studio/internal/store"
)

type experimentService struct {
	ctx      context.Context
	cancel   context.CancelFunc
	wake     chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	compiled map[string]*experiment.Runner
	worker   string
}

// StartExperiments resumes durable queued work. A worker holds the normal
// studio maintenance lease for only one bounded chunk, keeping backup/reset
// atomic without tying a long experiment to an HTTP request or browser tab.
func (s *Server) StartExperiments() {
	s.experimentLifecycle.Lock()
	defer s.experimentLifecycle.Unlock()
	if s.experimentClosed {
		return
	}
	if s.store == nil {
		return
	}
	s.experimentsOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		service := &experimentService{ctx: ctx, cancel: cancel, wake: make(chan struct{}, 1), compiled: map[string]*experiment.Runner{}, worker: "worker-" + rand.Text()}
		s.experiments = service
		service.wg.Add(1)
		go func() { defer service.wg.Done(); s.experimentWorker(service) }()
	})
}

func (s *Server) Close() error {
	s.experimentLifecycle.Lock()
	s.experimentClosed = true
	service := s.experiments
	s.experimentLifecycle.Unlock()
	if service != nil {
		service.cancel()
		service.wg.Wait()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.store.ReleaseExperimentWorker(ctx, service.worker)
	}
	return nil
}

func (s *Server) wakeExperiments() {
	s.StartExperiments()
	s.experimentLifecycle.Lock()
	service := s.experiments
	s.experimentLifecycle.Unlock()
	if service != nil {
		select {
		case service.wake <- struct{}{}:
		default:
		}
	}
}

func (s *Server) experimentRunner(ctx context.Context, lock experiment.DefinitionLock) (*experiment.Runner, error) {
	s.StartExperiments()
	s.experimentLifecycle.Lock()
	service := s.experiments
	s.experimentLifecycle.Unlock()
	if service == nil || service.ctx.Err() != nil {
		return nil, context.Canceled
	}
	service.mu.Lock()
	cached := service.compiled[lock.Digest]
	service.mu.Unlock()
	if cached != nil {
		return cached, nil
	}
	compiled, err := experiment.NewRunner(ctx, lock)
	if err != nil {
		return nil, err
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if len(service.compiled) >= 16 {
		for id := range service.compiled {
			delete(service.compiled, id)
			break
		}
	}
	service.compiled[lock.Digest] = compiled
	return compiled, nil
}

func (s *Server) experimentWorker(service *experimentService) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-service.ctx.Done():
			return
		case <-service.wake:
		case <-timer.C:
		}
		worked := s.experimentWorkerChunk(service)
		delay := 300 * time.Millisecond
		if worked {
			delay = 5 * time.Millisecond
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(delay)
	}
}

func experimentMessage(message string) string {
	if len(message) > 8192 {
		message = message[:8192]
		for !utf8.ValidString(message) {
			message = message[:len(message)-1]
		}
	}
	return message
}

func (s *Server) experimentWorkerChunk(service *experimentService) bool {
	select {
	case s.runs <- struct{}{}:
	case <-service.ctx.Done():
		return false
	default:
		return false
	}
	defer func() { <-s.runs }()
	ctx, cancel := context.WithTimeout(service.ctx, 20*time.Second)
	defer cancel()
	release, _, err := s.store.StudioRequest(ctx, "")
	if err != nil {
		return false
	}
	defer release()
	run, found, err := s.store.ClaimExperimentRun(ctx, service.worker)
	if err != nil {
		if service.ctx.Err() == nil {
			log.Printf("claim experiment: %v", err)
		}
		return false
	}
	if !found {
		return false
	}
	lock, err := s.store.ExperimentDefinition(ctx, run.DefinitionDigest)
	var compiled *experiment.Runner
	if err == nil {
		compiled, err = s.experimentRunner(ctx, lock)
	}
	previous := ""
	if err == nil && run.ChunkCount > 0 {
		var chunks []experiment.Chunk
		chunks, err = s.store.ExperimentChunks(ctx, run.ID, run.ChunkCount-2, 1)
		if err == nil {
			if len(chunks) != 1 {
				err = fmt.Errorf("preceding experiment chunk is missing")
			} else {
				previous = chunks[0].Digest
			}
		}
	}
	if err == nil {
		request := experiment.RunRequest{Name: run.Name, Definition: lock, Inputs: run.Inputs, Expected: run.Expected, Limits: run.Limits}
		reader := func(ctx context.Context, owner, instance, command string) (state.Receipt, bool, error) {
			// New generated command IDs cannot be in the archived journal. Avoid
			// a database round-trip per new tick; old IDs still use exact lookup.
			if strings.HasPrefix(command, "step") {
				n, parseErr := strconv.Atoi(strings.TrimPrefix(command, "step"))
				if parseErr == nil && n >= run.Checkpoint.Sequence {
					return state.Receipt{}, false, nil
				}
			}
			return s.store.ExperimentReceipt(ctx, run.ID, owner, instance, command)
		}
		var checkpoint experiment.Checkpoint
		var chunk experiment.Chunk
		checkpoint, chunk, err = compiled.Advance(ctx, request, run.Checkpoint, run.ChunkCount, previous, reader)
		if err == nil {
			err = s.store.CommitExperimentChunk(ctx, run.ID, service.worker, run.Version, checkpoint, chunk)
		}
	}
	if err != nil && !errors.Is(err, store.ErrExperimentChanged) && !errors.Is(err, store.ErrNotFound) {
		// A cancelled worker leaves its lease for a successor; a user control
		// wins the version fence and cannot be overwritten by this result.
		if service.ctx.Err() != nil {
			return true
		}
		status := "failed"
		if errors.Is(err, experiment.ErrExecutionLimit) || errors.Is(err, state.ErrLimit) || errors.Is(err, behavior.ErrLimit) || errors.Is(err, context.DeadlineExceeded) {
			status = "resource_limit"
		}
		failureCtx, done := context.WithTimeout(service.ctx, 5*time.Second)
		defer done()
		if saveErr := s.store.FailExperimentRun(failureCtx, run.ID, service.worker, run.Version, status, experimentMessage(err.Error())); saveErr != nil && !errors.Is(saveErr, store.ErrExperimentChanged) {
			log.Printf("record experiment %s failure: %v", run.ID, saveErr)
		}
	}
	return true
}

func decodeExperiment(w http.ResponseWriter, r *http.Request, value any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		fail(w, 400, "Invalid or oversized experiment JSON: "+experimentMessage(err.Error()), nil)
		return false
	}
	if decoder.Decode(new(any)) != io.EOF {
		fail(w, 400, "Experiment JSON must contain exactly one value.", nil)
		return false
	}
	return true
}

func experimentAPIError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, store.ErrNotFound) {
		fail(w, 404, "Experiment or saved evidence was not found.", nil)
	} else if errors.Is(err, store.ErrExperimentChanged) {
		fail(w, 409, err.Error(), nil)
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		fail(w, 408, "Experiment request was cancelled or exceeded its time limit.", nil)
	} else {
		fail(w, 422, experimentMessage(err.Error()), nil)
	}
	return true
}

type experimentSuiteRequest struct {
	Name         string                          `json:"name"`
	Definition   experiment.DefinitionLock       `json:"definition"`
	Datasets     []experiment.Dataset            `json:"datasets"`
	DatasetInput string                          `json:"datasetInput"`
	BaseInputs   map[string]model.TypedValue     `json:"baseInputs"`
	Axes         []experiment.MatrixAxis         `json:"axes"`
	Expectations map[string]experiment.Expected  `json:"expectations"`
	Limits       experiment.Limits               `json:"limits"`
	ImportSpec   *experiment.DelimitedImportSpec `json:"importSpec,omitempty"`
}

func (s *Server) experimentsAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/experiments")
	switch {
	case path == "/examples/scheduling/datasets":
		if !method(w, r, http.MethodGet) {
			return
		}
		example, err := experiment.SchedulingProjectExample(r.Context())
		if experimentAPIError(w, err) {
			return
		}
		datasets, err := experiment.SuppliedSchedulingDatasets(r.Context(), example.ImportSpec)
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, datasets)
	case path == "/examples/scheduling":
		if !method(w, r, http.MethodGet) {
			return
		}
		example, err := experiment.SchedulingProjectExample(r.Context())
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, example)
	case path == "/prepare":
		if !method(w, r, http.MethodPost) {
			return
		}
		var definition experiment.Definition
		if !decodeExperiment(w, r, &definition, experiment.MaxDefinitionBytes+1024) {
			return
		}
		ctx, done, ok := s.componentComputation(w, r)
		if !ok {
			return
		}
		defer done()
		lock, err := experiment.PrepareDefinition(ctx, definition)
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, lock)
	case path == "/import":
		if !method(w, r, http.MethodPost) {
			return
		}
		var body struct {
			Name    string                         `json:"name"`
			Content []byte                         `json:"content"`
			Spec    experiment.DelimitedImportSpec `json:"spec"`
		}
		if !decodeExperiment(w, r, &body, 12<<20) {
			return
		}
		datasets, err := experiment.ImportDataset(body.Name, body.Content, body.Spec)
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, datasets)
	case path == "/models/test":
		s.experimentModelTests(w, r)
	case path == "/suites":
		switch r.Method {
		case http.MethodGet:
			values, err := s.store.ExperimentSuites(r.Context())
			if experimentAPIError(w, err) {
				return
			}
			respond(w, 200, values)
		case http.MethodPost:
			s.createExperimentSuite(w, r)
		default:
			fail(w, 405, "Method not allowed.", nil)
		}
	case path == "/runs":
		switch r.Method {
		case http.MethodGet:
			values, err := s.store.ExperimentRuns(r.Context(), r.URL.Query().Get("suite"))
			if experimentAPIError(w, err) {
				return
			}
			respond(w, 200, values)
		case http.MethodPost:
			s.createExperimentRun(w, r)
		default:
			fail(w, 405, "Method not allowed.", nil)
		}
	case strings.HasPrefix(path, "/definitions/"):
		if !method(w, r, http.MethodGet) {
			return
		}
		lock, err := s.store.ExperimentDefinition(r.Context(), strings.TrimPrefix(path, "/definitions/"))
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, lock)
	case strings.HasPrefix(path, "/suites/"):
		parts := strings.Split(strings.TrimPrefix(path, "/suites/"), "/")
		if len(parts) == 2 && (parts[1] == "pause" || parts[1] == "resume" || parts[1] == "cancel") {
			if !method(w, r, http.MethodPost) {
				return
			}
			if _, err := s.store.ControlExperimentSuite(r.Context(), parts[0], parts[1]); experimentAPIError(w, err) {
				return
			}
			suite, err := s.store.ExperimentSuite(r.Context(), parts[0])
			if experimentAPIError(w, err) {
				return
			}
			if parts[1] == "resume" {
				s.wakeExperiments()
			}
			respond(w, 200, suite)
			return
		}
		if len(parts) == 2 && parts[1] == "retry" {
			s.retryExperimentSuite(w, r, parts[0])
			return
		}
		if len(parts) == 2 && parts[1] == "export" {
			s.exportExperimentSuite(w, r, parts[0])
			return
		}
		if len(parts) != 1 {
			fail(w, 404, "Experiment route was not found.", nil)
			return
		}
		if !method(w, r, http.MethodGet) {
			return
		}
		value, err := s.store.ExperimentSuite(r.Context(), parts[0])
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, value)
	case strings.HasPrefix(path, "/runs/"):
		parts := strings.Split(strings.TrimPrefix(path, "/runs/"), "/")
		if len(parts) == 2 {
			switch parts[1] {
			case "pause", "resume", "cancel":
				if !method(w, r, http.MethodPost) {
					return
				}
				if experimentAPIError(w, s.store.ControlExperimentRun(r.Context(), parts[0], parts[1])) {
					return
				}
				value, err := s.store.ExperimentRun(r.Context(), parts[0])
				if experimentAPIError(w, err) {
					return
				}
				if parts[1] == "resume" {
					s.wakeExperiments()
				}
				respond(w, 200, value)
				return
			case "evidence":
				s.experimentEvidence(w, r, parts[0])
				return
			case "export":
				s.exportExperimentRun(w, r, parts[0])
				return
			}
		}
		if len(parts) != 1 {
			fail(w, 404, "Experiment route was not found.", nil)
			return
		}
		if !method(w, r, http.MethodGet) {
			return
		}
		value, err := s.store.ExperimentRun(r.Context(), parts[0])
		if experimentAPIError(w, err) {
			return
		}
		respond(w, 200, value)
	default:
		fail(w, 404, "Experiment route was not found.", nil)
	}
}

func (s *Server) createExperimentSuite(w http.ResponseWriter, r *http.Request) {
	var body experimentSuiteRequest
	if !decodeExperiment(w, r, &body, 16<<20) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	compiled, err := s.experimentRunner(ctx, body.Definition)
	if experimentAPIError(w, err) {
		return
	}
	contracts, err := experiment.DefinitionContracts(body.Definition)
	if experimentAPIError(w, err) {
		return
	}
	cases, err := experiment.ExpandBatch(body.Datasets, body.DatasetInput, body.BaseInputs, body.Axes, experiment.BatchContext{DefinitionDigest: body.Definition.Digest, DataContracts: contracts})
	if experimentAPIError(w, err) {
		return
	}
	limits, err := experiment.NormalizeLimits(body.Limits)
	if experimentAPIError(w, err) {
		return
	}
	body.Limits = limits
	if len(body.Expectations) > experiment.MaxBatchCases*2 {
		fail(w, 422, "Too many independent expectations.", nil)
		return
	}
	suiteID := "suite-" + rand.Text()
	entries := make([]store.ExperimentRunSeed, 0, len(cases))
	for _, item := range cases {
		var expected *experiment.Expected
		if value, ok := body.Expectations[item.ID]; ok {
			copy := value
			expected = &copy
		} else if value, ok := body.Expectations[item.InputDigest]; ok {
			copy := value
			expected = &copy
		}
		name := body.Name
		if name == "" {
			name = body.Definition.Definition.Name
		}
		if len(name) > 140 {
			name = name[:140]
		}
		name += " · " + item.ID[:12]
		request := experiment.RunRequest{Name: name, Definition: body.Definition, Inputs: item.Inputs, Expected: expected, Limits: limits}
		checkpoint, err := compiled.Start(ctx, request)
		if experimentAPIError(w, err) {
			return
		}
		entries = append(entries, store.ExperimentRunSeed{ID: "experiment-" + rand.Text(), Request: request, Checkpoint: checkpoint, Meta: store.ExperimentRunMeta{SuiteID: suiteID, CaseID: item.ID, Dataset: item.Dataset}})
	}
	name := body.Name
	if name == "" {
		name = body.Definition.Definition.Name
	}
	metadata, _ := json.Marshal(body)
	// Definitions are pinned once in the suite; do not duplicate megabytes of
	// model source in its reusable input context.
	var inputs map[string]json.RawMessage
	_ = json.Unmarshal(metadata, &inputs)
	delete(inputs, "definition")
	metadata, _ = json.Marshal(inputs)
	suite, err := s.store.CreateExperimentBatch(ctx, suiteID, name, body.Definition, entries, metadata)
	if experimentAPIError(w, err) {
		return
	}
	s.wakeExperiments()
	respond(w, 201, suite)
}

func (s *Server) createExperimentRun(w http.ResponseWriter, r *http.Request) {
	var request experiment.RunRequest
	if !decodeExperiment(w, r, &request, 12<<20) {
		return
	}
	limits, err := experiment.NormalizeLimits(request.Limits)
	if experimentAPIError(w, err) {
		return
	}
	request.Limits = limits
	compiled, err := s.experimentRunner(r.Context(), request.Definition)
	if experimentAPIError(w, err) {
		return
	}
	checkpoint, err := compiled.Start(r.Context(), request)
	if experimentAPIError(w, err) {
		return
	}
	if request.Name == "" {
		request.Name = request.Definition.Definition.Name
	}
	run, err := s.store.CreateExperimentRun(r.Context(), "experiment-"+rand.Text(), request, checkpoint, store.ExperimentRunMeta{})
	if experimentAPIError(w, err) {
		return
	}
	s.wakeExperiments()
	respond(w, 201, run)
}

func (s *Server) retryExperimentSuite(w http.ResponseWriter, r *http.Request, id string) {
	if !method(w, r, http.MethodPost) {
		return
	}
	var body struct {
		Selection string `json:"selection"`
	}
	if !decodeExperiment(w, r, &body, 4096) {
		return
	}
	if body.Selection != "all" && body.Selection != "failed" && body.Selection != "incomplete" {
		fail(w, 422, "Choose all, failed or incomplete cases.", nil)
		return
	}
	suite, err := s.store.ExperimentSuite(r.Context(), id)
	if experimentAPIError(w, err) {
		return
	}
	compiled, err := s.experimentRunner(r.Context(), suite.Definition)
	if experimentAPIError(w, err) {
		return
	}
	newID := "suite-" + rand.Text()
	entries := []store.ExperimentRunSeed{}
	for _, item := range suite.Cases {
		selected := body.Selection == "all" || body.Selection == "failed" && (item.Status == "failed" || item.Status == "completed" && item.Verified && !item.Passed) || body.Selection == "incomplete" && (item.Status == "resource_limit" || item.Status == "inconclusive" || item.Status == "cancelled")
		if !selected {
			continue
		}
		original, err := s.store.ExperimentRun(r.Context(), item.ID)
		if experimentAPIError(w, err) {
			return
		}
		request := experiment.RunRequest{Name: original.Name, Definition: suite.Definition, Inputs: original.Inputs, Expected: original.Expected, Limits: original.Limits}
		checkpoint, err := compiled.Start(r.Context(), request)
		if experimentAPIError(w, err) {
			return
		}
		entries = append(entries, store.ExperimentRunSeed{ID: "experiment-" + rand.Text(), Request: request, Checkpoint: checkpoint, Meta: store.ExperimentRunMeta{SuiteID: newID, CaseID: item.CaseID, Dataset: item.Dataset}})
	}
	if len(entries) == 0 {
		fail(w, 422, "There are no matching finished cases to rerun.", nil)
		return
	}
	name := suite.Name
	if len(name) > 180 {
		name = name[:180]
	}
	value, err := s.store.CreateExperimentBatch(r.Context(), newID, name+" · rerun", suite.Definition, entries, suite.Inputs)
	if experimentAPIError(w, err) {
		return
	}
	s.wakeExperiments()
	respond(w, 201, value)
}

func (s *Server) experimentEvidence(w http.ResponseWriter, r *http.Request, id string) {
	if !method(w, r, http.MethodGet) {
		return
	}
	after, limit := 0, 100
	var err error
	if raw := r.URL.Query().Get("after"); raw != "" {
		after, err = strconv.Atoi(raw)
		if err != nil {
			fail(w, 422, "Invalid evidence offset.", nil)
			return
		}
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			fail(w, 422, "Invalid evidence limit.", nil)
			return
		}
	}
	if after < 0 || limit < 1 || limit > 500 {
		fail(w, 422, "Evidence needs a nonnegative offset and1–500 steps.", nil)
		return
	}
	run, err := s.store.ExperimentRun(r.Context(), id)
	if experimentAPIError(w, err) {
		return
	}
	steps, err := s.store.ExperimentEvidence(r.Context(), id, after, limit)
	if experimentAPIError(w, err) {
		return
	}
	next := after
	if len(steps) > 0 {
		next = steps[len(steps)-1].Sequence + 1
	}
	respond(w, 200, struct {
		Steps   []experiment.Step `json:"steps"`
		Next    int               `json:"next"`
		HasMore bool              `json:"hasMore"`
	}{steps, next, next < run.Checkpoint.Sequence})
}

func (s *Server) exportExperimentSuite(w http.ResponseWriter, r *http.Request, id string) {
	if !method(w, r, http.MethodGet) {
		return
	}
	suite, err := s.store.ExperimentSuite(r.Context(), id)
	if experimentAPIError(w, err) {
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.json"`, id))
	respond(w, 200, struct {
		Format string                      `json:"format"`
		Suite  store.ExperimentSuiteRecord `json:"suite"`
	}{"sdl.experiment-suite.v1", suite})
}

func (s *Server) exportExperimentRun(w http.ResponseWriter, r *http.Request, id string) {
	if !method(w, r, http.MethodGet) {
		return
	}
	run, err := s.store.ExperimentRun(r.Context(), id)
	if experimentAPIError(w, err) {
		return
	}
	lock, err := s.store.ExperimentDefinition(r.Context(), run.DefinitionDigest)
	if experimentAPIError(w, err) {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.json"`, id))
	w.WriteHeader(200)
	write := func(value any) bool { return json.NewEncoder(w).Encode(value) == nil }
	if _, err := io.WriteString(w, `{"format":"sdl.experiment-evidence.v1","definition":`); err != nil {
		return
	}
	if !write(lock) {
		return
	}
	if _, err := io.WriteString(w, `,"run":`); err != nil {
		return
	}
	if !write(run) {
		return
	}
	if _, err := io.WriteString(w, `,"chunks":[`); err != nil {
		return
	}
	first := true
	after := -1
	for {
		chunks, err := s.store.ExperimentChunks(r.Context(), id, after, 10)
		if err != nil {
			return
		}
		if len(chunks) == 0 {
			break
		}
		for _, chunk := range chunks {
			if chunk.Index >= run.ChunkCount {
				_, _ = io.WriteString(w, "]}")
				return
			}
			if !first {
				if _, err := io.WriteString(w, ","); err != nil {
					return
				}
			}
			first = false
			if !write(chunk) {
				return
			}
			after = chunk.Index
		}
		if len(chunks) < 10 {
			break
		}
	}
	_, _ = io.WriteString(w, "]}")
}

func (s *Server) experimentModelTests(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	var body struct {
		Definition experiment.DefinitionLock `json:"definition"`
	}
	if !decodeExperiment(w, r, &body, experiment.MaxDefinitionBytes+4096) {
		return
	}
	ctx, done, ok := s.componentComputation(w, r)
	if !ok {
		return
	}
	defer done()
	if _, err := experiment.NewRunner(ctx, body.Definition); experimentAPIError(w, err) {
		return
	}
	type modelResult struct {
		NodeID   string   `json:"nodeId"`
		Name     string   `json:"name"`
		Kind     string   `json:"kind"`
		Tests    int      `json:"tests"`
		Passed   int      `json:"passed"`
		Failed   int      `json:"failed"`
		Verified bool     `json:"verified"`
		Issues   []string `json:"issues"`
	}
	response := struct {
		Models   []modelResult `json:"models"`
		Passed   bool          `json:"passed"`
		Verified bool          `json:"verified"`
	}{Models: []modelResult{}, Passed: true, Verified: true}
	seen := map[string]bool{}
	check := func(nodeID, name string, bundle model.ComponentBundle) error {
		if seen[bundle.Root.Digest] {
			return nil
		}
		seen[bundle.Root.Digest] = true
		result, err := behavior.Test(ctx, bundle)
		if err != nil {
			return err
		}
		row := modelResult{NodeID: nodeID, Name: name, Kind: "component", Tests: len(result.Cases), Verified: len(result.Cases) > 0, Issues: []string{}}
		for _, tc := range result.Cases {
			if tc.Passed {
				row.Passed++
			} else {
				row.Failed++
				row.Issues = append(row.Issues, tc.Name+": "+tc.Error)
			}
		}
		response.Models = append(response.Models, row)
		response.Verified = response.Verified && row.Verified
		response.Passed = response.Passed && row.Verified && row.Failed == 0
		return nil
	}
	for _, node := range body.Definition.Definition.Nodes {
		if node.Call != nil {
			if experimentAPIError(w, check(node.ID, node.Name, node.Call.Bundle)) {
				return
			}
		}
		if node.ForEach != nil {
			if experimentAPIError(w, check(node.ID, node.Name, node.ForEach.Call.Bundle)) {
				return
			}
		}
		if node.Owner != nil {
			for _, command := range node.Owner.Machine.Machine.Commands {
				if experimentAPIError(w, check(node.ID, node.Name+" / "+command.Name, command.Decision)) {
					return
				}
			}
		}
	}
	if len(response.Models) == 0 {
		response.Verified, response.Passed = false, false
	}
	respond(w, 200, response)
}
