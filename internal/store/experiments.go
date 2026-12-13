package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"

	"software-studio/internal/experiment"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

const MaxExperimentCheckpointBytes = 8 << 20
const MaxExperimentChunkBytes = 32 << 20
const MaxExperimentRunBytes = 16 << 20

var ErrExperimentChanged = errors.New("experiment changed or its worker lease expired; reload before continuing")
var experimentIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
var experimentDigestPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

type ExperimentRunMeta struct {
	SuiteID string `json:"suiteId"`
	CaseID  string `json:"caseId"`
	Dataset string `json:"dataset"`
}
type ExperimentRunRecord struct {
	ID               string                      `json:"id"`
	Name             string                      `json:"name"`
	SuiteID          string                      `json:"suiteId"`
	CaseID           string                      `json:"caseId"`
	Dataset          string                      `json:"dataset"`
	DefinitionDigest string                      `json:"definitionDigest"`
	CreatedAt        string                      `json:"createdAt"`
	UpdatedAt        string                      `json:"updatedAt"`
	Status           string                      `json:"status"`
	Message          string                      `json:"message"`
	Inputs           map[string]model.TypedValue `json:"inputs"`
	Expected         *experiment.Expected        `json:"expected,omitempty"`
	Limits           experiment.Limits           `json:"limits"`
	Checkpoint       experiment.Checkpoint       `json:"checkpoint"`
	ChunkCount       int                         `json:"chunkCount"`
	Version          int64                       `json:"version"`
	LeaseOwner       string                      `json:"-"`
	LeaseUntil       time.Time                   `json:"-"`
}
type ExperimentRunSummary struct {
	ID               string                      `json:"id"`
	Name             string                      `json:"name"`
	SuiteID          string                      `json:"suiteId"`
	CaseID           string                      `json:"caseId"`
	Dataset          string                      `json:"dataset"`
	DefinitionDigest string                      `json:"definitionDigest"`
	CreatedAt        string                      `json:"createdAt"`
	UpdatedAt        string                      `json:"updatedAt"`
	Status           string                      `json:"status"`
	Message          string                      `json:"message"`
	Sequence         int                         `json:"sequence"`
	Operations       int64                       `json:"operations"`
	Invocations      int64                       `json:"invocations"`
	Verified         bool                        `json:"verified"`
	Passed           bool                        `json:"passed"`
	Outputs          map[string]model.TypedValue `json:"outputs"`
	ChunkCount       int                         `json:"chunkCount"`
}
type ExperimentSuiteRecord struct {
	ID         string                    `json:"id"`
	Name       string                    `json:"name"`
	CreatedAt  string                    `json:"createdAt"`
	Definition experiment.DefinitionLock `json:"definition"`
	CaseCount  int                       `json:"caseCount"`
	Counts     map[string]int            `json:"counts"`
	Cases      []ExperimentRunSummary    `json:"cases"`
	Inputs     json.RawMessage           `json:"inputs"`
}
type ExperimentRunSeed struct {
	ID         string
	Request    experiment.RunRequest
	Checkpoint experiment.Checkpoint
	Meta       ExperimentRunMeta
}
type ExperimentSuiteSummary struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	CreatedAt        string         `json:"createdAt"`
	DefinitionDigest string         `json:"definitionDigest"`
	CaseCount        int            `json:"caseCount"`
	Counts           map[string]int `json:"counts"`
}

func initializeExperiments(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS experiment_definitions (digest TEXT PRIMARY KEY,body JSON NOT NULL,created_at TIMESTAMPTZ NOT NULL);
CREATE TABLE IF NOT EXISTS experiment_suites (id TEXT PRIMARY KEY,name TEXT NOT NULL,definition_digest TEXT NOT NULL REFERENCES experiment_definitions(digest),case_count INTEGER NOT NULL,created_at TIMESTAMPTZ NOT NULL,inputs JSON NOT NULL DEFAULT '{}');
ALTER TABLE experiment_suites ADD COLUMN IF NOT EXISTS inputs JSON NOT NULL DEFAULT '{}';
CREATE TABLE IF NOT EXISTS experiment_runs (id TEXT PRIMARY KEY,definition_digest TEXT NOT NULL REFERENCES experiment_definitions(digest),suite_id TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL,updated_at TIMESTAMPTZ NOT NULL,status TEXT NOT NULL,message TEXT NOT NULL,lease_owner TEXT NOT NULL,lease_until TIMESTAMPTZ NOT NULL,version BIGINT NOT NULL,chunk_count INTEGER NOT NULL,body JSON NOT NULL,summary JSON NOT NULL);
CREATE INDEX IF NOT EXISTS experiment_runs_claim ON experiment_runs(status,lease_until,created_at,id);
CREATE INDEX IF NOT EXISTS experiment_runs_suite ON experiment_runs(suite_id,created_at,id);
CREATE TABLE IF NOT EXISTS experiment_chunks (run_id TEXT NOT NULL REFERENCES experiment_runs(id),chunk_index INTEGER NOT NULL,digest TEXT NOT NULL,body JSON NOT NULL,PRIMARY KEY(run_id,chunk_index));
CREATE INDEX IF NOT EXISTS experiment_chunks_sequence ON experiment_chunks(run_id,((body->>'endSequence')::integer));
CREATE TABLE IF NOT EXISTS experiment_receipts (run_id TEXT NOT NULL REFERENCES experiment_runs(id),owner_id TEXT NOT NULL,instance_id TEXT NOT NULL,command_id TEXT NOT NULL,body JSON NOT NULL,PRIMARY KEY(run_id,owner_id,instance_id,command_id));
CREATE TABLE IF NOT EXISTS experiment_effects (run_id TEXT NOT NULL REFERENCES experiment_runs(id),owner_id TEXT NOT NULL,instance_id TEXT NOT NULL,effect_id TEXT NOT NULL,body JSON NOT NULL,PRIMARY KEY(run_id,owner_id,effect_id));
`)
	return err
}
func experimentJSON(value any, maximum int) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if len(raw) > maximum {
		return nil, fmt.Errorf("experiment value exceeds %d bytes", maximum)
	}
	return raw, nil
}
func experimentName(value string, max int) bool {
	return strings.TrimSpace(value) != "" && len(value) <= max && !strings.ContainsRune(value, '\x00')
}
func experimentMetaValid(meta ExperimentRunMeta) bool {
	return (meta.SuiteID == "" || experimentIDPattern.MatchString(meta.SuiteID)) && (meta.CaseID == "" || experimentIDPattern.MatchString(meta.CaseID)) && len(meta.Dataset) <= 512 && !strings.ContainsRune(meta.Dataset, '\x00')
}
func scalarExperimentOutputs(values map[string]model.TypedValue) map[string]model.TypedValue {
	result := map[string]model.TypedValue{}
	for name, value := range values {
		switch value.Type {
		case "integer", "boolean", "string":
			result[name] = value
		case "record":
			for field, scalar := range value.Record {
				if scalar.Type == "integer" || scalar.Type == "boolean" || scalar.Type == "string" {
					result[name+"."+field] = scalar
				}
			}
		}
	}
	return result
}
func experimentSummary(run ExperimentRunRecord) ExperimentRunSummary {
	return ExperimentRunSummary{ID: run.ID, Name: run.Name, SuiteID: run.SuiteID, CaseID: run.CaseID, Dataset: run.Dataset, DefinitionDigest: run.DefinitionDigest, CreatedAt: run.CreatedAt, UpdatedAt: run.UpdatedAt, Status: run.Status, Message: run.Message, Sequence: run.Checkpoint.Sequence, Operations: run.Checkpoint.Operations, Invocations: run.Checkpoint.Invocations, Verified: run.Checkpoint.Verified, Passed: run.Checkpoint.Passed, Outputs: scalarExperimentOutputs(run.Checkpoint.Outputs), ChunkCount: run.ChunkCount}
}

func (s *Store) SaveExperimentDefinition(ctx context.Context, lock experiment.DefinitionLock) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := experimentJSON(lock.Definition, experiment.MaxDefinitionBytes)
	if err != nil {
		return err
	}
	if !experimentDigestPattern.MatchString(lock.Digest) || bytesHash(raw) != lock.Digest {
		return fmt.Errorf("invalid experiment definition digest")
	}
	var exists bool
	if err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM experiment_definitions WHERE digest=$1)`, lock.Digest).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err = experiment.DefinitionContracts(lock); err != nil {
		return err
	}
	body, err := experimentJSON(lock, experiment.MaxDefinitionBytes+1024)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO experiment_definitions(digest,body,created_at) VALUES($1,$2,$3) ON CONFLICT(digest) DO NOTHING`, lock.Digest, string(body), time.Now().UTC())
	return err
}
func (s *Store) ExperimentDefinition(ctx context.Context, digest string) (experiment.DefinitionLock, error) {
	var lock experiment.DefinitionLock
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT body FROM experiment_definitions WHERE digest=$1`, digest).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return lock, ErrNotFound
	}
	if err != nil {
		return lock, err
	}
	err = json.Unmarshal(raw, &lock)
	return lock, err
}

const experimentRunColumns = `body,status,message,version,chunk_count,updated_at,lease_owner,lease_until`

func scanExperimentRun(row rowScanner) (ExperimentRunRecord, error) {
	var run ExperimentRunRecord
	var raw []byte
	var updated time.Time
	var status, message, owner string
	var version int64
	var chunks int
	var until time.Time
	if err := row.Scan(&raw, &status, &message, &version, &chunks, &updated, &owner, &until); err != nil {
		return run, err
	}
	if err := json.Unmarshal(raw, &run); err != nil {
		return run, err
	}
	run.Status, run.Message, run.Version, run.ChunkCount, run.UpdatedAt, run.LeaseOwner, run.LeaseUntil = status, message, version, chunks, updated.UTC().Format(time.RFC3339Nano), owner, until
	return run, nil
}
func (s *Store) CreateExperimentRun(ctx context.Context, id string, req experiment.RunRequest, cp experiment.Checkpoint, meta ExperimentRunMeta) (ExperimentRunRecord, error) {
	var err error
	req.Limits, err = experiment.NormalizeLimits(req.Limits)
	if err != nil {
		return ExperimentRunRecord{}, err
	}
	if !experimentIDPattern.MatchString(id) || !experimentName(req.Name, 200) || !experimentMetaValid(meta) {
		return ExperimentRunRecord{}, fmt.Errorf("invalid experiment run identity or metadata")
	}
	if cp.Sequence != 0 || cp.DefinitionDigest != req.Definition.Digest || cp.InputDigest != hashExperimentValue(req.Inputs) || cp.Operations != 0 || cp.Invocations != 0 || cp.EvidenceBytes != 0 {
		return ExperimentRunRecord{}, fmt.Errorf("initial experiment checkpoint does not match the frozen request")
	}
	if err := validateExperimentInitial(req, cp); err != nil {
		return ExperimentRunRecord{}, err
	}
	if err := validateExperimentCheckpoint(cp, req.Limits); err != nil {
		return ExperimentRunRecord{}, err
	}
	if err := s.SaveExperimentDefinition(ctx, req.Definition); err != nil {
		return ExperimentRunRecord{}, err
	}
	contracts, err := experiment.DefinitionContracts(req.Definition)
	if err != nil {
		return ExperimentRunRecord{}, err
	}
	if issues := model.ValidateStructuredBehaviorValues(req.Inputs, req.Definition.Definition.Inputs, contracts); len(issues) != 0 {
		return ExperimentRunRecord{}, fmt.Errorf("invalid experiment inputs: %s", issues[0].Message)
	}
	if err = validateExperimentExpected(req.Expected, req.Definition.Definition.Outputs, contracts); err != nil {
		return ExperimentRunRecord{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	run := ExperimentRunRecord{ID: id, Name: req.Name, SuiteID: meta.SuiteID, CaseID: meta.CaseID, Dataset: meta.Dataset, DefinitionDigest: req.Definition.Digest, CreatedAt: now.Format(time.RFC3339Nano), UpdatedAt: now.Format(time.RFC3339Nano), Status: "queued", Message: "queued", Inputs: req.Inputs, Expected: req.Expected, Limits: req.Limits, Checkpoint: cp}
	body, err := experimentJSON(run, MaxExperimentRunBytes)
	if err != nil {
		return run, err
	}
	summary, err := experimentJSON(experimentSummary(run), 1<<20)
	if err != nil {
		return run, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return run, err
	}
	defer tx.Rollback()
	if meta.SuiteID != "" {
		var digest string
		var capacity int
		if err = tx.QueryRowContext(ctx, `SELECT definition_digest,case_count FROM experiment_suites WHERE id=$1 FOR UPDATE`, meta.SuiteID).Scan(&digest, &capacity); errors.Is(err, sql.ErrNoRows) {
			return run, ErrNotFound
		}
		if err != nil {
			return run, err
		}
		if digest != run.DefinitionDigest {
			return run, fmt.Errorf("suite definition differs from run definition")
		}
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM experiment_runs WHERE suite_id=$1`, meta.SuiteID).Scan(&count); err != nil {
			return run, err
		}
		if count >= capacity {
			return run, fmt.Errorf("suite case capacity exhausted")
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO experiment_runs(id,definition_digest,suite_id,created_at,updated_at,status,message,lease_owner,lease_until,version,chunk_count,body,summary) VALUES($1,$2,$3,$4,$4,'queued','queued','',to_timestamp(0),0,0,$5,$6)`, id, run.DefinitionDigest, meta.SuiteID, now, string(body), string(summary))
	if err != nil {
		return run, err
	}
	if err = tx.Commit(); err != nil {
		return run, err
	}
	return run, nil
}
func hashExperimentValue(value any) string { raw, _ := json.Marshal(value); return bytesHash(raw) }
func validateExperimentCheckpoint(cp experiment.Checkpoint, limits experiment.Limits) error {
	var err error
	limits, err = experiment.NormalizeLimits(limits)
	if err != nil {
		return err
	}
	statusOK := cp.Status == "running" || cp.Status == "completed" || cp.Status == "failed" || cp.Status == "resource_limit" || cp.Status == "inconclusive"
	if !experimentDigestPattern.MatchString(cp.DefinitionDigest) || !experimentDigestPattern.MatchString(cp.InputDigest) || cp.Sequence < 0 || cp.Sequence > limits.MaxTransitions || cp.Operations < 0 || cp.Operations > limits.MaxOperations || cp.Invocations < 0 || cp.Invocations > limits.MaxInvocations || cp.EvidenceBytes < 0 || cp.EvidenceBytes > limits.MaxEvidenceBytes || !statusOK || len(cp.Message) > 16384 || strings.ContainsRune(cp.Message, '\x00') || (cp.Passed && !cp.Verified) || len(cp.Variables) > 48 || len(cp.Owners) > 8 || len(cp.Cursors) > 64 || len(cp.Iterations) > 64 || len(cp.Outputs) > 16 || len(cp.Issues) > 200 {
		return fmt.Errorf("invalid or over-budget experiment checkpoint")
	}
	_, err = experimentJSON(cp, MaxExperimentCheckpointBytes)
	return err
}
func validateExperimentInitial(req experiment.RunRequest, cp experiment.Checkpoint) error {
	if cp.Status != "running" || cp.NodeID != req.Definition.Definition.Entry || cp.Verified || cp.Passed || len(cp.Owners) != 0 || len(cp.Cursors) != 0 || len(cp.Iterations) != 0 || len(cp.Outputs) != 0 || len(cp.Issues) != 0 || len(cp.Variables) != len(req.Definition.Definition.Variables) {
		return fmt.Errorf("experiment must begin at its declared initial checkpoint")
	}
	for _, variable := range req.Definition.Definition.Variables {
		value, ok := cp.Variables[variable.Name]
		if !ok || !reflect.DeepEqual(value, variable.Initial) {
			return fmt.Errorf("initial experiment variable differs from its pinned definition")
		}
	}
	return nil
}
func validateExperimentExpected(expected *experiment.Expected, ports []model.BehaviorPort, contracts []model.DataContractLock) error {
	if expected == nil {
		return nil
	}
	if len(expected.Outputs) > 16 || len(expected.AnyOf) > 16 {
		return fmt.Errorf("too many experiment expectations")
	}
	if _, err := experimentJSON(expected, 256<<10); err != nil {
		return err
	}
	types := map[string]model.BehaviorPort{}
	for _, port := range ports {
		types[port.Name] = port
	}
	check := func(name string, value model.TypedValue) error {
		port, ok := types[name]
		if !ok || port.Type != value.Type || !reflect.DeepEqual(port.RecordRef, value.RecordRef) {
			return fmt.Errorf("expected output %s has a different exact type", name)
		}
		if issues := model.ValidateStructuredTypedValue(value, contracts); len(issues) != 0 {
			return fmt.Errorf("invalid expected output %s: %s", name, issues[0].Message)
		}
		return nil
	}
	for name, value := range expected.Outputs {
		if err := check(name, value); err != nil {
			return err
		}
	}
	for name, values := range expected.AnyOf {
		if _, overlap := expected.Outputs[name]; overlap || len(values) < 1 || len(values) > 16 {
			return fmt.Errorf("invalid expected output alternatives")
		}
		for _, value := range values {
			if err := check(name, value); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Store) ExperimentRun(ctx context.Context, id string) (ExperimentRunRecord, error) {
	run, err := scanExperimentRun(s.db.QueryRowContext(ctx, `SELECT `+experimentRunColumns+` FROM experiment_runs WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return run, ErrNotFound
	}
	return run, err
}
func (s *Store) ExperimentRuns(ctx context.Context, suiteID string) ([]ExperimentRunSummary, error) {
	limit := 200
	if suiteID != "" {
		limit = experiment.MaxBatchCases
	}
	rows, err := s.db.QueryContext(ctx, `SELECT summary,status,message,chunk_count,updated_at FROM experiment_runs WHERE ($1='' OR suite_id=$1) ORDER BY created_at DESC,id ASC LIMIT $2`, suiteID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExperimentRunSummary{}
	for rows.Next() {
		var summary ExperimentRunSummary
		var raw []byte
		var status, message string
		var chunks int
		var updated time.Time
		if err = rows.Scan(&raw, &status, &message, &chunks, &updated); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &summary); err != nil {
			return nil, err
		}
		summary.Status, summary.Message, summary.ChunkCount, summary.UpdatedAt = status, message, chunks, updated.UTC().Format(time.RFC3339Nano)
		out = append(out, summary)
	}
	return out, rows.Err()
}

func (s *Store) CreateExperimentSuite(ctx context.Context, id, name string, definition experiment.DefinitionLock, caseCount int) (ExperimentSuiteRecord, error) {
	if !experimentIDPattern.MatchString(id) || !experimentName(name, 200) || caseCount < 1 || caseCount > experiment.MaxBatchCases {
		return ExperimentSuiteRecord{}, fmt.Errorf("invalid experiment suite identity or case count")
	}
	if err := s.SaveExperimentDefinition(ctx, definition); err != nil {
		return ExperimentSuiteRecord{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	_, err := s.db.ExecContext(ctx, `INSERT INTO experiment_suites(id,name,definition_digest,case_count,created_at) VALUES($1,$2,$3,$4,$5)`, id, name, definition.Digest, caseCount, now)
	if err != nil {
		return ExperimentSuiteRecord{}, err
	}
	return ExperimentSuiteRecord{ID: id, Name: name, CreatedAt: now.Format(time.RFC3339Nano), Definition: definition, CaseCount: caseCount, Counts: map[string]int{}, Cases: []ExperimentRunSummary{}, Inputs: json.RawMessage(`{}`)}, nil
}

// CreateExperimentBatch validates the complete bounded matrix before publishing
// any queued work. The source definition is shared by digest, while suite
// inputs retain the exact import/matrix context for reuse and export.
func (s *Store) CreateExperimentBatch(ctx context.Context, id, name string, definition experiment.DefinitionLock, entries []ExperimentRunSeed, inputs json.RawMessage) (ExperimentSuiteRecord, error) {
	if !experimentIDPattern.MatchString(id) || !experimentName(name, 200) || len(entries) < 1 || len(entries) > experiment.MaxBatchCases {
		return ExperimentSuiteRecord{}, fmt.Errorf("invalid experiment batch identity or capacity")
	}
	if len(inputs) == 0 {
		inputs = json.RawMessage(`{}`)
	}
	if len(inputs) > experiment.MaxBatchBytes || !json.Valid(inputs) || strings.TrimSpace(string(inputs))[0] != '{' {
		return ExperimentSuiteRecord{}, fmt.Errorf("invalid or oversized experiment batch input context")
	}
	if err := s.SaveExperimentDefinition(ctx, definition); err != nil {
		return ExperimentSuiteRecord{}, err
	}
	contracts, err := experiment.DefinitionContracts(definition)
	if err != nil {
		return ExperimentSuiteRecord{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	created := now.Format(time.RFC3339Nano)
	bodies, summaries := []json.RawMessage{}, []json.RawMessage{}
	seenIDs, seenCases := map[string]bool{}, map[string]bool{}
	total := len(inputs)
	cases := []ExperimentRunSummary{}
	for _, entry := range entries {
		if err = ctx.Err(); err != nil {
			return ExperimentSuiteRecord{}, err
		}
		req, cp, meta := entry.Request, entry.Checkpoint, entry.Meta
		req.Limits, err = experiment.NormalizeLimits(req.Limits)
		if err != nil {
			return ExperimentSuiteRecord{}, err
		}
		if meta.SuiteID == "" {
			meta.SuiteID = id
		}
		if !experimentIDPattern.MatchString(entry.ID) || seenIDs[entry.ID] || !experimentName(req.Name, 200) || !experimentMetaValid(meta) || meta.SuiteID != id || meta.CaseID == "" || seenCases[meta.CaseID] || req.Definition.Digest != definition.Digest {
			return ExperimentSuiteRecord{}, fmt.Errorf("invalid, duplicate or mismatched batch case")
		}
		seenIDs[entry.ID], seenCases[meta.CaseID] = true, true
		if cp.Sequence != 0 || cp.Operations != 0 || cp.Invocations != 0 || cp.EvidenceBytes != 0 || cp.DefinitionDigest != definition.Digest || cp.InputDigest != hashExperimentValue(req.Inputs) {
			return ExperimentSuiteRecord{}, fmt.Errorf("batch checkpoint differs from its frozen input")
		}
		if err = validateExperimentInitial(req, cp); err != nil {
			return ExperimentSuiteRecord{}, err
		}
		if err = validateExperimentCheckpoint(cp, req.Limits); err != nil {
			return ExperimentSuiteRecord{}, err
		}
		if issues := model.ValidateStructuredBehaviorValues(req.Inputs, definition.Definition.Inputs, contracts); len(issues) != 0 {
			return ExperimentSuiteRecord{}, fmt.Errorf("invalid batch inputs: %s", issues[0].Message)
		}
		if err = validateExperimentExpected(req.Expected, definition.Definition.Outputs, contracts); err != nil {
			return ExperimentSuiteRecord{}, err
		}
		run := ExperimentRunRecord{ID: entry.ID, Name: req.Name, SuiteID: id, CaseID: meta.CaseID, Dataset: meta.Dataset, DefinitionDigest: definition.Digest, CreatedAt: created, UpdatedAt: created, Status: "queued", Message: "queued", Inputs: req.Inputs, Expected: req.Expected, Limits: req.Limits, Checkpoint: cp}
		body, e := experimentJSON(run, MaxExperimentRunBytes)
		if e != nil {
			return ExperimentSuiteRecord{}, e
		}
		summary := experimentSummary(run)
		raw, e := experimentJSON(summary, 1<<20)
		if e != nil {
			return ExperimentSuiteRecord{}, e
		}
		total += len(body) + len(raw)
		if total > experiment.MaxBatchBytes {
			return ExperimentSuiteRecord{}, fmt.Errorf("experiment batch storage exceeds 64 MiB")
		}
		bodies = append(bodies, body)
		summaries = append(summaries, raw)
		cases = append(cases, summary)
	}
	rawBodies, _ := json.Marshal(bodies)
	rawSummaries, _ := json.Marshal(summaries)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ExperimentSuiteRecord{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO experiment_suites(id,name,definition_digest,case_count,created_at,inputs) VALUES($1,$2,$3,$4,$5,$6)`, id, name, definition.Digest, len(entries), now, string(inputs)); err != nil {
		return ExperimentSuiteRecord{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO experiment_runs(id,definition_digest,suite_id,created_at,updated_at,status,message,lease_owner,lease_until,version,chunk_count,body,summary)
SELECT b.value->>'id',$3,$4,$5,$5,'queued','queued','',to_timestamp(0),0,0,b.value,s.value FROM json_array_elements($1::json) WITH ORDINALITY b(value,n) JOIN json_array_elements($2::json) WITH ORDINALITY s(value,n) ON s.n=b.n`, string(rawBodies), string(rawSummaries), definition.Digest, id, now)
	if err != nil {
		return ExperimentSuiteRecord{}, err
	}
	if err = tx.Commit(); err != nil {
		return ExperimentSuiteRecord{}, err
	}
	return ExperimentSuiteRecord{ID: id, Name: name, CreatedAt: created, Definition: definition, CaseCount: len(entries), Counts: map[string]int{"queued": len(entries)}, Cases: cases, Inputs: append(json.RawMessage{}, inputs...)}, nil
}
func (s *Store) ExperimentSuite(ctx context.Context, id string) (ExperimentSuiteRecord, error) {
	var suite ExperimentSuiteRecord
	var created time.Time
	var digest string
	err := s.db.QueryRowContext(ctx, `SELECT name,definition_digest,case_count,created_at,inputs FROM experiment_suites WHERE id=$1`, id).Scan(&suite.Name, &digest, &suite.CaseCount, &created, &suite.Inputs)
	if errors.Is(err, sql.ErrNoRows) {
		return suite, ErrNotFound
	}
	if err != nil {
		return suite, err
	}
	suite.ID, suite.CreatedAt = id, created.UTC().Format(time.RFC3339Nano)
	suite.Definition, err = s.ExperimentDefinition(ctx, digest)
	if err != nil {
		return suite, err
	}
	suite.Cases, err = s.ExperimentRuns(ctx, id)
	if err != nil {
		return suite, err
	}
	suite.Counts = map[string]int{}
	for _, run := range suite.Cases {
		suite.Counts[run.Status]++
	}
	return suite, nil
}
func (s *Store) ExperimentSuites(ctx context.Context) ([]ExperimentSuiteSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.id,s.name,s.definition_digest,s.case_count,s.created_at,COALESCE((SELECT json_object_agg(status,n) FROM (SELECT status,count(*) n FROM experiment_runs WHERE suite_id=s.id GROUP BY status) c),'{}'::json) FROM experiment_suites s ORDER BY s.created_at DESC,s.id ASC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ExperimentSuiteSummary{}
	for rows.Next() {
		var suite ExperimentSuiteSummary
		var created time.Time
		var counts []byte
		if err = rows.Scan(&suite.ID, &suite.Name, &suite.DefinitionDigest, &suite.CaseCount, &created, &counts); err != nil {
			return nil, err
		}
		suite.CreatedAt = created.UTC().Format(time.RFC3339Nano)
		if err = json.Unmarshal(counts, &suite.Counts); err != nil {
			return nil, err
		}
		result = append(result, suite)
	}
	return result, rows.Err()
}

func (s *Store) ClaimExperimentRun(ctx context.Context, workerID string) (ExperimentRunRecord, bool, error) {
	if !experimentIDPattern.MatchString(workerID) {
		return ExperimentRunRecord{}, false, fmt.Errorf("invalid experiment worker identity")
	}
	query := `UPDATE experiment_runs SET status='running',message='running',lease_owner=$1,lease_until=clock_timestamp()+interval '90 seconds',version=version+1,updated_at=clock_timestamp() WHERE id=(SELECT id FROM experiment_runs WHERE status='queued' OR (status='running' AND lease_until<=clock_timestamp()) ORDER BY updated_at,id FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING ` + experimentRunColumns
	run, err := scanExperimentRun(s.db.QueryRowContext(ctx, query, workerID))
	if errors.Is(err, sql.ErrNoRows) {
		return run, false, nil
	}
	return run, err == nil, err
}
func (s *Store) ControlExperimentRun(ctx context.Context, id, action string) error {
	if action != "pause" && action != "resume" && action != "cancel" {
		return fmt.Errorf("unknown experiment control action")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM experiment_runs WHERE id=$1 FOR UPDATE`, id).Scan(&status); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	next := status
	switch action {
	case "pause":
		if status == "paused" {
			return tx.Commit()
		}
		if status != "queued" && status != "running" {
			return ErrExperimentChanged
		}
		next = "paused"
	case "resume":
		if status == "queued" || status == "running" {
			return tx.Commit()
		}
		if status != "paused" {
			return ErrExperimentChanged
		}
		next = "queued"
	case "cancel":
		if status == "cancelled" {
			return tx.Commit()
		}
		if status != "queued" && status != "running" && status != "paused" {
			return ErrExperimentChanged
		}
		next = "cancelled"
	}
	_, err = tx.ExecContext(ctx, `UPDATE experiment_runs SET status=$2,message=$3,lease_owner='',lease_until=to_timestamp(0),version=version+1,updated_at=clock_timestamp() WHERE id=$1`, id, next, action+" requested")
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ControlExperimentSuite fences every affected worker in one transaction and
// one update. Completed and other terminal cases retain their exact history.
func (s *Store) ControlExperimentSuite(ctx context.Context, suiteID, action string) (int, error) {
	if !experimentIDPattern.MatchString(suiteID) {
		return 0, fmt.Errorf("invalid experiment suite identity")
	}
	var status, predicate string
	switch action {
	case "pause":
		status = "paused"
		predicate = `status IN ('queued','running')`
	case "resume":
		status = "queued"
		predicate = `status='paused'`
	case "cancel":
		status = "cancelled"
		predicate = `status IN ('queued','running','paused')`
	default:
		return 0, fmt.Errorf("unknown experiment suite control action")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var id string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM experiment_suites WHERE id=$1 FOR UPDATE`, suiteID).Scan(&id); errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	// The predicate is selected only from the fixed strings above. Identifiers,
	// actions and all user text remain bound values.
	result, err := tx.ExecContext(ctx, `UPDATE experiment_runs SET status=$2,message=$3,lease_owner='',lease_until=to_timestamp(0),version=version+1,updated_at=clock_timestamp() WHERE suite_id=$1 AND `+predicate, suiteID, status, "suite "+action+" requested")
	if err != nil {
		return 0, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return int(changed), nil
}

// FailExperimentRun records a worker failure without publishing any partially
// evaluated transition. The last committed variables/owned values remain; the
// terminal marker is separate from the sealed chunk evidence chain.
func (s *Store) FailExperimentRun(ctx context.Context, id, workerID string, expectedVersion int64, status, message string) error {
	if !experimentIDPattern.MatchString(id) || !experimentIDPattern.MatchString(workerID) || expectedVersion < 0 || (status != "failed" && status != "resource_limit" && status != "inconclusive") || len(message) > 16384 || strings.ContainsRune(message, '\x00') {
		return fmt.Errorf("invalid experiment failure metadata")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	run, err := scanExperimentRun(tx.QueryRowContext(ctx, `SELECT `+experimentRunColumns+` FROM experiment_runs WHERE id=$1 FOR UPDATE`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if run.Status != "running" || run.LeaseOwner != workerID || run.Version != expectedVersion || !run.LeaseUntil.After(time.Now().UTC()) {
		return ErrExperimentChanged
	}
	run.Status, run.Message = status, message
	run.Checkpoint.Status, run.Checkpoint.Message = status, message
	run.Checkpoint.Verified, run.Checkpoint.Passed = false, false
	run.Version++
	run.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	body, err := experimentJSON(run, MaxExperimentRunBytes)
	if err != nil {
		return err
	}
	summary, err := experimentJSON(experimentSummary(run), 1<<20)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE experiment_runs SET body=$2,summary=$3,status=$4,message=$5,version=$6,updated_at=$7,lease_owner='',lease_until=to_timestamp(0) WHERE id=$1`, id, string(body), string(summary), status, message, run.Version, run.UpdatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ExperimentReceipt(ctx context.Context, runID, ownerID, instanceID, commandID string) (state.Receipt, bool, error) {
	var receipt state.Receipt
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT body FROM experiment_receipts WHERE run_id=$1 AND owner_id=$2 AND instance_id=$3 AND command_id=$4`, runID, ownerID, instanceID, commandID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return receipt, false, nil
	}
	if err != nil {
		return receipt, false, err
	}
	err = json.Unmarshal(raw, &receipt)
	return receipt, err == nil, err
}
func (s *Store) ExperimentChunks(ctx context.Context, runID string, after, limit int) ([]experiment.Chunk, error) {
	if after < -1 || limit < 1 || limit > 100 {
		return nil, fmt.Errorf("invalid experiment chunk page")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT body FROM experiment_chunks WHERE run_id=$1 AND chunk_index>$2 ORDER BY chunk_index LIMIT $3`, runID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []experiment.Chunk{}
	for rows.Next() {
		var raw []byte
		var chunk experiment.Chunk
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &chunk); err != nil {
			return nil, err
		}
		result = append(result, chunk)
	}
	return result, rows.Err()
}

// ExperimentEvidence seeks by the indexed end sequence rather than scanning
// the earlier run history. afterSequence is inclusive; returned pages are also
// bounded by 32 MiB so large typed snapshots cannot amplify an API response.
func (s *Store) ExperimentEvidence(ctx context.Context, runID string, afterSequence, limit int) ([]experiment.Step, error) {
	if afterSequence < 0 || limit < 1 || limit > 500 {
		return nil, fmt.Errorf("invalid experiment evidence page")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT body FROM experiment_chunks WHERE run_id=$1 AND (body->>'endSequence')::integer>$2 ORDER BY chunk_index LIMIT 501`, runID, afterSequence)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	steps := []experiment.Step{}
	total := 0
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		var chunk experiment.Chunk
		if err = json.Unmarshal(raw, &chunk); err != nil {
			return nil, err
		}
		for _, step := range chunk.Steps {
			if step.Sequence < afterSequence {
				continue
			}
			encoded, e := json.Marshal(step)
			if e != nil {
				return nil, e
			}
			if total+len(encoded) > MaxExperimentChunkBytes {
				if len(steps) == 0 {
					return nil, fmt.Errorf("experiment evidence step exceeds page capacity")
				}
				return steps, nil
			}
			steps = append(steps, step)
			total += len(encoded)
			if len(steps) == limit {
				return steps, nil
			}
		}
	}
	return steps, rows.Err()
}

func (s *Store) CommitExperimentChunk(ctx context.Context, id, workerID string, expectedVersion int64, cp experiment.Checkpoint, chunk experiment.Chunk) error {
	if !experimentIDPattern.MatchString(id) || !experimentIDPattern.MatchString(workerID) || expectedVersion < 0 {
		return fmt.Errorf("invalid experiment commit identity")
	}
	body, err := experimentJSON(chunk, MaxExperimentChunkBytes)
	if err != nil {
		return err
	}
	copy := chunk
	copy.Digest = ""
	if !experimentDigestPattern.MatchString(chunk.Digest) || hashExperimentValue(copy) != chunk.Digest {
		return fmt.Errorf("experiment chunk digest mismatch")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	run, err := scanExperimentRun(tx.QueryRowContext(ctx, `SELECT `+experimentRunColumns+` FROM experiment_runs WHERE id=$1 FOR UPDATE`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if run.Status != "running" || run.LeaseOwner != workerID || run.Version != expectedVersion || !run.LeaseUntil.After(time.Now().UTC()) {
		return ErrExperimentChanged
	}
	if err = validateExperimentCheckpoint(cp, run.Limits); err != nil {
		return err
	}
	if cp.DefinitionDigest != run.DefinitionDigest || cp.InputDigest != run.Checkpoint.InputDigest || cp.Sequence < run.Checkpoint.Sequence || cp.Operations < run.Checkpoint.Operations || cp.Invocations < run.Checkpoint.Invocations || cp.EvidenceBytes < run.Checkpoint.EvidenceBytes {
		return fmt.Errorf("experiment checkpoint pins or counters regressed")
	}
	if chunk.Index != run.ChunkCount || chunk.StartSequence != run.Checkpoint.Sequence || chunk.EndSequence != cp.Sequence || chunk.EndSequence-chunk.StartSequence != len(chunk.Steps) || len(chunk.Steps) > run.Limits.ChunkTransitions || hashExperimentValue(chunk.Before) != hashExperimentValue(run.Checkpoint) || !reflect.DeepEqual(chunk.After, cp) {
		return fmt.Errorf("experiment chunk does not extend the current checkpoint")
	}
	var operations, invocations int64
	for i, step := range chunk.Steps {
		if step.Sequence != chunk.StartSequence+i {
			return fmt.Errorf("experiment step sequence is discontinuous")
		}
		if step.Decision != nil {
			operations += int64(step.Decision.Operations)
			invocations += int64(step.Decision.Invocations)
		}
		if step.State != nil && step.State.Decision != nil {
			operations += int64(step.State.Decision.Operations)
			invocations += int64(step.State.Decision.Invocations)
		}
	}
	if cp.Operations-run.Checkpoint.Operations != operations || cp.Invocations-run.Checkpoint.Invocations != invocations || cp.EvidenceBytes-run.Checkpoint.EvidenceBytes != int64(len(body)) {
		return fmt.Errorf("experiment accounting differs from its sealed evidence")
	}
	if len(chunk.Steps) == 0 && (cp.Status == "running" || len(chunk.Receipts) != 0 || len(chunk.Effects) != 0) {
		return fmt.Errorf("an empty chunk must record a terminal result without new journal entries")
	}
	previous := ""
	if run.ChunkCount > 0 {
		if err = tx.QueryRowContext(ctx, `SELECT digest FROM experiment_chunks WHERE run_id=$1 AND chunk_index=$2`, id, run.ChunkCount-1).Scan(&previous); err != nil {
			return err
		}
	}
	if chunk.PreviousDigest != previous {
		return fmt.Errorf("experiment evidence chain changed")
	}
	if err = validateExperimentJournal(run.Checkpoint, cp, chunk); err != nil {
		return err
	}
	for _, entry := range chunk.Receipts {
		raw, e := experimentJSON(entry.Receipt, 1<<20)
		if e != nil {
			return e
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO experiment_receipts(run_id,owner_id,instance_id,command_id,body) VALUES($1,$2,$3,$4,$5)`, id, entry.Owner, entry.InstanceID, entry.Receipt.CommandID, string(raw)); err != nil {
			return err
		}
	}
	for _, entry := range chunk.Effects {
		raw, e := experimentJSON(entry.Effect, 1<<20)
		if e != nil {
			return e
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO experiment_effects(run_id,owner_id,instance_id,effect_id,body) VALUES($1,$2,$3,$4,$5)`, id, entry.Owner, entry.Effect.InstanceID, entry.Effect.ID, string(raw)); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO experiment_chunks(run_id,chunk_index,digest,body) VALUES($1,$2,$3,$4)`, id, chunk.Index, chunk.Digest, string(body)); err != nil {
		return err
	}
	run.Checkpoint = cp
	run.ChunkCount++
	run.Version++
	run.Status = cp.Status
	run.Message = cp.Message
	run.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	// A worker owns one chunk, not an entire potentially long run. Releasing
	// here lets the fair queue schedule the next case immediately.
	run.LeaseOwner = ""
	run.LeaseUntil = time.Unix(0, 0).UTC()
	record, err := experimentJSON(run, MaxExperimentRunBytes)
	if err != nil {
		return err
	}
	summary, err := experimentJSON(experimentSummary(run), 1<<20)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE experiment_runs SET body=$2,summary=$3,status=$4,message=$5,version=$6,chunk_count=$7,updated_at=$8,lease_owner=$9,lease_until=$10 WHERE id=$1`, id, string(record), string(summary), run.Status, run.Message, run.Version, run.ChunkCount, run.UpdatedAt, run.LeaseOwner, run.LeaseUntil)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ReleaseExperimentWorker(ctx context.Context, workerID string) error {
	if !experimentIDPattern.MatchString(workerID) {
		return fmt.Errorf("invalid experiment worker identity")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE experiment_runs SET lease_owner='',lease_until=to_timestamp(0),status='queued',message='worker stopped; queued for continuation',version=version+1,updated_at=clock_timestamp() WHERE lease_owner=$1 AND status='running'`, workerID)
	return err
}

func validateExperimentJournal(before, after experiment.Checkpoint, chunk experiment.Chunk) error {
	if len(chunk.Receipts) > len(chunk.Steps) || len(chunk.Effects) > len(chunk.Receipts)*8 {
		return fmt.Errorf("experiment journal exceeds its transition capacity")
	}
	type key struct{ owner, instance string }
	type counters struct {
		revision          int64
		receipts, effects int
	}
	prior := map[key]counters{}
	next := map[key]counters{}
	for owner, cp := range before.Owners {
		for _, instance := range cp.State.Instances {
			prior[key{owner, instance.ID}] = counters{instance.Revision, instance.ReceiptCount, instance.EffectCount}
		}
	}
	for owner, old := range before.Owners {
		current, ok := after.Owners[owner]
		if !ok || current.NodeID != old.NodeID || current.State.MachineHash != old.State.MachineHash || current.State.Steps < old.State.Steps || len(current.State.Instances) != len(old.State.Instances) {
			return fmt.Errorf("experiment owner checkpoint changed identity or regressed")
		}
		for _, instance := range old.State.Instances {
			found := false
			for _, candidate := range current.State.Instances {
				if candidate.ID == instance.ID {
					found = true
					if hashExperimentValue(instance.Initial) != hashExperimentValue(candidate.Initial) {
						return fmt.Errorf("experiment restart baseline changed")
					}
				}
			}
			if !found {
				return fmt.Errorf("experiment owner instance disappeared")
			}
		}
	}
	for owner, cp := range after.Owners {
		if !experimentName(owner, 128) || !experimentDigestPattern.MatchString(cp.State.MachineHash) || cp.State.Steps < 0 || cp.State.Steps > 10_000_000 || len(cp.State.Instances) < 1 || len(cp.State.Instances) > 8 {
			return fmt.Errorf("invalid experiment owner checkpoint")
		}
		totalReceipts := 0
		for _, instance := range cp.State.Instances {
			k := key{owner, instance.ID}
			if _, duplicate := next[k]; duplicate || !experimentName(instance.ID, 128) || instance.Revision < 0 || instance.ReceiptCount < 0 || instance.ReceiptCount > cp.State.Steps || instance.Revision > int64(instance.ReceiptCount) || instance.EffectCount < 0 || instance.EffectCount > instance.ReceiptCount*8 {
				return fmt.Errorf("invalid experiment owner protocol counters")
			}
			totalReceipts += instance.ReceiptCount
			next[k] = counters{instance.Revision, instance.ReceiptCount, instance.EffectCount}
		}
		if totalReceipts > cp.State.Steps {
			return fmt.Errorf("experiment receipts exceed owner transitions")
		}
	}
	fresh := map[key]counters{}
	receipts := map[string]experiment.JournalReceipt{}
	effectIDs := map[string]experiment.JournalReceipt{}
	revisions := map[key]int64{}
	for k, v := range prior {
		revisions[k] = v.revision
	}
	for _, entry := range chunk.Receipts {
		r := entry.Receipt
		k := key{entry.Owner, entry.InstanceID}
		identity := entry.Owner + "/" + entry.InstanceID + "/" + r.CommandID
		if _, exists := next[k]; !exists || !experimentName(r.CommandID, 128) || !experimentName(r.Command, 128) || !experimentDigestPattern.MatchString(r.RequestHash) || r.Revision < 0 || len(r.Outputs) > 16 || len(r.EffectIDs) > 8 {
			return fmt.Errorf("invalid experiment receipt journal entry")
		}
		if _, duplicate := receipts[identity]; duplicate {
			return fmt.Errorf("duplicate experiment receipt")
		}
		receipts[identity] = entry
		if r.Accepted {
			revisions[k]++
		} else if len(r.EffectIDs) != 0 {
			return fmt.Errorf("denied receipt cannot produce effects")
		}
		if r.Revision != revisions[k] {
			return fmt.Errorf("journal receipt revision differs from committed protocol")
		}
		v := fresh[k]
		v.receipts++
		if r.Accepted {
			v.revision++
		}
		fresh[k] = v
		for _, id := range r.EffectIDs {
			effectKey := entry.Owner + "/" + id
			if !experimentDigestPattern.MatchString(id) {
				return fmt.Errorf("invalid experiment effect identity")
			}
			if _, duplicate := effectIDs[effectKey]; duplicate {
				return fmt.Errorf("duplicate experiment effect identity")
			}
			effectIDs[effectKey] = entry
		}
	}
	seenEffects := map[string]bool{}
	for _, entry := range chunk.Effects {
		effect := entry.Effect
		k := key{entry.Owner, effect.InstanceID}
		effectKey := entry.Owner + "/" + effect.ID
		receipt, found := effectIDs[effectKey]
		if !found || seenEffects[effectKey] || receipt.InstanceID != effect.InstanceID || receipt.Receipt.CommandID != effect.CommandID || receipt.Receipt.Revision != effect.Revision || !experimentName(effect.Effect, 128) || len(effect.Payload) > 16 {
			return fmt.Errorf("experiment effect does not match its fresh immutable receipt")
		}
		seenEffects[effectKey] = true
		v := fresh[k]
		v.effects++
		fresh[k] = v
	}
	if len(seenEffects) != len(effectIDs) {
		return fmt.Errorf("experiment effect payload journal is incomplete")
	}
	for k, current := range next {
		old, added := prior[k], fresh[k]
		if current.revision-old.revision != added.revision || current.receipts-old.receipts != added.receipts || current.effects-old.effects != added.effects {
			return fmt.Errorf("experiment checkpoint counters differ from the journal")
		}
	}
	return nil
}
