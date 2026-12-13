package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"software-studio/internal/experiment"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

func experimentStoreInteger(n int64) model.TypedValue {
	return model.TypedValue{Type: "integer", Integer: &n}
}
func experimentStoreText(s string) model.TypedValue {
	return model.TypedValue{Type: "string", String: &s}
}
func experimentStoreFixture(t *testing.T, commands int) experiment.RunRequest {
	t.Helper()
	machine := model.ExampleStateScenarios()[0].Machine
	ref := machine.Machine.Commands[0].Inputs[0].RecordRef
	request := model.TypedValue{Type: "record", RecordRef: ref, Record: map[string]model.TypedValue{"tenantId": experimentStoreText("tenantDefault"), "resourceId": experimentStoreText("resourceDefault"), "quantity": experimentStoreInteger(1)}}
	literal := func(v model.TypedValue) experiment.Binding { return experiment.Binding{Literal: &v} }
	nodes := []experiment.Node{{ID: "owner", Name: "Create resource owner", Kind: "owner", Owner: &experiment.Owner{ID: "resource", Machine: machine, Initial: map[string]experiment.Binding{"available": literal(experimentStoreInteger(100))}}, Next: "reserve0"}}
	for i := 0; i < commands; i++ {
		next := fmt.Sprintf("reserve%d", i+1)
		if i == commands-1 {
			next = "finish"
		}
		nodes = append(nodes, experiment.Node{ID: fmt.Sprintf("reserve%d", i), Name: "Reserve one resource", Kind: "command", Command: &experiment.Command{Owner: "resource", Command: "reserve", Inputs: map[string]experiment.Binding{"request": literal(request)}, Assign: map[string]string{"remaining": "remaining"}}, Next: next})
	}
	nodes = append(nodes, experiment.Node{ID: "finish", Name: "Return remaining resources", Kind: "end", Outputs: map[string]experiment.Binding{"remaining": {Variable: "remaining"}}})
	definition, err := experiment.PrepareDefinition(context.Background(), experiment.Definition{SchemaVersion: 1, ID: "test.persistent-experiment", Version: "1.0.0", Name: "Persistent portable experiment", Description: "Exercises storage and journals without scheduler-specific runner logic.", DataContracts: machine.Machine.DataContracts, Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{{Name: "remaining", Type: "integer"}}, Variables: []experiment.Variable{{Name: "remaining", Type: "integer", Initial: experimentStoreInteger(0)}}, Entry: "owner", Nodes: nodes, Timeline: []experiment.TimelineMapping{}})
	if err != nil {
		t.Fatal(err)
	}
	return experiment.RunRequest{Name: "Resource reservation evidence", Definition: definition, Inputs: map[string]model.TypedValue{}, Expected: &experiment.Expected{Outputs: map[string]model.TypedValue{"remaining": experimentStoreInteger(int64(100 - commands))}}, Limits: experiment.Limits{ChunkTransitions: 3}}
}
func experimentStoreSeed(t *testing.T, id, suite string, request experiment.RunRequest) ExperimentRunSeed {
	t.Helper()
	cp, err := experiment.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	return ExperimentRunSeed{ID: id, Request: request, Checkpoint: cp, Meta: ExperimentRunMeta{SuiteID: suite, CaseID: id, Dataset: "sample/tasks.txt"}}
}
func experimentStoreReader(s *Store, runID string) experiment.ReceiptReader {
	return func(ctx context.Context, owner, instance, command string) (state.Receipt, bool, error) {
		return s.ExperimentReceipt(ctx, runID, owner, instance, command)
	}
}

func TestExperimentAtomicBatchChunksJournalAndReopen(t *testing.T) {
	s, url := maintenanceStore(t)
	ctx := context.Background()
	req := experimentStoreFixture(t, 10)
	seed := experimentStoreSeed(t, "run-a", "suite-a", req)
	metadata := json.RawMessage(`{"datasets":["sample/tasks.txt"],"datasetInput":"tasks","axes":[]}`)
	suite, err := s.CreateExperimentBatch(ctx, "suite-a", "Portable resource matrix", req.Definition, []ExperimentRunSeed{seed}, metadata)
	if err != nil || suite.CaseCount != 1 || suite.Counts["queued"] != 1 {
		t.Fatal(suite, err)
	}
	run, claimed, err := s.ClaimExperimentRun(ctx, "worker-a")
	if err != nil || !claimed || run.ID != "run-a" {
		t.Fatal(run, claimed, err)
	}
	previous := ""
	index := 0
	for run.Checkpoint.Status == "running" {
		cp, chunk, err := experiment.Advance(ctx, req, run.Checkpoint, index, previous, experimentStoreReader(s, run.ID))
		if err != nil {
			t.Fatal(err)
		}
		if err = s.CommitExperimentChunk(ctx, run.ID, run.LeaseOwner, run.Version, cp, chunk); err != nil {
			t.Fatalf("chunk%d: %v", index, err)
		}
		previous = chunk.Digest
		index++
		run, err = s.ExperimentRun(ctx, run.ID)
		if err != nil {
			t.Fatal(err)
		}
		if run.Status == "running" {
			worker := "worker-a"
			if index%2 == 1 {
				worker = "worker-b"
			}
			run, claimed, err = s.ClaimExperimentRun(ctx, worker)
			if err != nil || !claimed {
				t.Fatal("running chunk was not immediately reclaimable", run, claimed, err)
			}
		}
	}
	if index != 4 || run.Status != "completed" || run.Checkpoint.Sequence != 12 || !run.Checkpoint.Verified || !run.Checkpoint.Passed || *run.Checkpoint.Outputs["remaining"].Integer != 90 {
		t.Fatal("wrong durable final result", run)
	}
	chunks, err := s.ExperimentChunks(ctx, run.ID, -1, 100)
	if err != nil || len(chunks) != 4 {
		t.Fatal(chunks, err)
	}
	for i, chunk := range chunks {
		if chunk.Index != i || chunk.Digest != experiment.ChunkDigest(chunk) || (i > 0 && chunk.PreviousDigest != chunks[i-1].Digest) {
			t.Fatal("broken chunk evidence chain", chunk)
		}
	}
	page, err := s.ExperimentChunks(ctx, run.ID, 0, 1)
	if err != nil || len(page) != 1 || page[0].Index != 1 {
		t.Fatal("chunk pagination", page, err)
	}
	evidence, err := s.ExperimentEvidence(ctx, run.ID, 8, 3)
	if err != nil || len(evidence) != 3 || evidence[0].Sequence != 8 || evidence[2].Sequence != 10 {
		t.Fatal("late evidence page", evidence, err)
	}
	journal, found, err := s.ExperimentReceipt(ctx, run.ID, "resource", "resource", "step1")
	if err != nil || !found || journal.Revision != 1 || *journal.Outputs["remaining"].Integer != 99 {
		t.Fatal(journal, found, err)
	}
	if _, found, err = s.ExperimentReceipt(ctx, run.ID, "other-owner", "resource", "step1"); err != nil || found {
		t.Fatal("journal escaped owner scope", found, err)
	}
	owner := run.Checkpoint.Owners["resource"]
	session, err := state.RestoreStream(ctx, req.Definition.Definition.Nodes[0].Owner.Machine, owner.State, func(ctx context.Context, instance, command string) (state.Receipt, bool, error) {
		return s.ExperimentReceipt(ctx, run.ID, "resource", instance, command)
	})
	if err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	record := *req.Definition.Definition.Nodes[1].Command.Inputs["request"].Literal
	replay, err := session.Apply(ctx, model.StateStep{Kind: "command", InstanceID: "resource", CommandID: "step1", Command: "reserve", ExpectedRevision: &zero, Inputs: map[string]model.TypedValue{"request": record}})
	if err != nil || replay.Status != "replayed" || *replay.Receipt.Outputs["remaining"].Integer != 99 {
		t.Fatal("archived journal did not preserve original replay", replay, err)
	}
	var definitions, receipts, effects int
	for table, target := range map[string]*int{"experiment_definitions": &definitions, "experiment_receipts": &receipts, "experiment_effects": &effects} {
		if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	if definitions != 1 || receipts != 10 || effects != 10 {
		t.Fatal("source duplication or missing immutable facts", definitions, receipts, effects)
	}
	suite, err = s.ExperimentSuite(ctx, "suite-a")
	if err != nil || suite.Counts["completed"] != 1 || !reflect.DeepEqual(suite.Inputs, metadata) || len(suite.Cases) != 1 || len(suite.Cases[0].Outputs) != 1 {
		t.Fatal(suite, err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	stored, err := s.ExperimentRun(ctx, run.ID)
	if err != nil || !reflect.DeepEqual(stored, run) {
		t.Fatal("run changed across reopen", stored, err)
	}
	source, err := s.ExperimentDefinition(ctx, req.Definition.Digest)
	if err != nil || !reflect.DeepEqual(source, req.Definition) {
		t.Fatal("source definition pin changed", err)
	}
}

func TestExperimentControlLeaseAndInvalidCommitAreAtomic(t *testing.T) {
	s, _ := maintenanceStore(t)
	ctx := context.Background()
	req := experimentStoreFixture(t, 4)
	seed := experimentStoreSeed(t, "controlled", "", req)
	if _, err := s.CreateExperimentRun(ctx, seed.ID, req, seed.Checkpoint, seed.Meta); err != nil {
		t.Fatal(err)
	}
	run, ok, err := s.ClaimExperimentRun(ctx, "old-worker")
	if err != nil || !ok {
		t.Fatal(err)
	}
	cp, chunk, err := experiment.Advance(ctx, req, run.Checkpoint, 0, "", experimentStoreReader(s, run.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ControlExperimentRun(ctx, run.ID, "pause"); err != nil {
		t.Fatal(err)
	}
	if err = s.CommitExperimentChunk(ctx, run.ID, "old-worker", run.Version, cp, chunk); !errors.Is(err, ErrExperimentChanged) {
		t.Fatal("worker overwrote pause", err)
	}
	paused, _ := s.ExperimentRun(ctx, run.ID)
	if paused.Status != "paused" || paused.Checkpoint.Sequence != 0 || paused.ChunkCount != 0 {
		t.Fatal(paused)
	}
	if err = s.ControlExperimentRun(ctx, run.ID, "resume"); err != nil {
		t.Fatal(err)
	}
	run, ok, err = s.ClaimExperimentRun(ctx, "new-worker")
	if err != nil || !ok {
		t.Fatal(err)
	}
	tampered := chunk
	tampered.PreviousDigest = "wrong"
	tampered.Digest = experiment.ChunkDigest(tampered)
	if err = s.CommitExperimentChunk(ctx, run.ID, "new-worker", run.Version, cp, tampered); err == nil {
		t.Fatal("accepted a broken evidence chain")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM experiment_receipts WHERE run_id=$1`, run.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("failed commit leaked journal rows", count, err)
	}
	if err = s.CommitExperimentChunk(ctx, run.ID, "new-worker", run.Version, cp, chunk); err != nil {
		t.Fatal(err)
	}
	run, _ = s.ExperimentRun(ctx, run.ID)
	if err = s.ControlExperimentRun(ctx, run.ID, "cancel"); err != nil {
		t.Fatal(err)
	}
	if err = s.FailExperimentRun(ctx, run.ID, "new-worker", run.Version, "failed", "late worker error"); !errors.Is(err, ErrExperimentChanged) {
		t.Fatal("late error overwrote cancellation", err)
	}
	cancelled, _ := s.ExperimentRun(ctx, run.ID)
	if cancelled.Status != "cancelled" || cancelled.Checkpoint.Sequence != 3 || cancelled.ChunkCount != 1 {
		t.Fatal(cancelled)
	}
	seed = experimentStoreSeed(t, "lease-recovery", "", req)
	if _, err = s.CreateExperimentRun(ctx, seed.ID, req, seed.Checkpoint, seed.Meta); err != nil {
		t.Fatal(err)
	}
	expired, ok, err := s.ClaimExperimentRun(ctx, "expired-worker")
	if err != nil || !ok {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE experiment_runs SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1`, expired.ID); err != nil {
		t.Fatal(err)
	}
	recovered, ok, err := s.ClaimExperimentRun(ctx, "recovered-worker")
	if err != nil || !ok || recovered.ID != expired.ID || recovered.Version <= expired.Version {
		t.Fatal(recovered, ok, err)
	}
	if err = s.FailExperimentRun(ctx, expired.ID, "expired-worker", expired.Version, "failed", "obsolete lease"); !errors.Is(err, ErrExperimentChanged) {
		t.Fatal(err)
	}
	if err = s.FailExperimentRun(ctx, recovered.ID, "recovered-worker", recovered.Version, "resource_limit", "explicit work allowance exhausted"); err != nil {
		t.Fatal(err)
	}
	failed, _ := s.ExperimentRun(ctx, recovered.ID)
	if failed.Status != "resource_limit" || failed.Checkpoint.Sequence != 0 || failed.ChunkCount != 0 || failed.Checkpoint.Passed {
		t.Fatal("failure exposed partial proof", failed)
	}
}

func TestExperimentBatchValidationAndConcurrentClaims(t *testing.T) {
	s, _ := maintenanceStore(t)
	ctx := context.Background()
	req := experimentStoreFixture(t, 2)
	a, b := experimentStoreSeed(t, "case-a", "batch", req), experimentStoreSeed(t, "case-b", "batch", req)
	bad := b
	bad.Checkpoint.InputDigest = "wrong"
	if _, err := s.CreateExperimentBatch(ctx, "batch", "Atomic matrix", req.Definition, []ExperimentRunSeed{a, bad}, nil); err == nil {
		t.Fatal("invalid case published partial matrix")
	}
	if _, err := s.ExperimentSuite(ctx, "batch"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	runs, _ := s.ExperimentRuns(ctx, "")
	if len(runs) != 0 {
		t.Fatal("invalid matrix left queued cases")
	}
	if _, err := s.CreateExperimentBatch(ctx, "batch", "Atomic matrix", req.Definition, []ExperimentRunSeed{a, b}, nil); err != nil {
		t.Fatal(err)
	}
	collisionA, collisionC := experimentStoreSeed(t, "case-a", "collision", req), experimentStoreSeed(t, "case-c", "collision", req)
	if _, err := s.CreateExperimentBatch(ctx, "collision", "Constraint rollback", req.Definition, []ExperimentRunSeed{collisionA, collisionC}, nil); err == nil {
		t.Fatal("duplicate stored ID was overwritten")
	}
	if _, err := s.ExperimentSuite(ctx, "collision"); !errors.Is(err, ErrNotFound) {
		t.Fatal("failed bulk insert left a partial suite", err)
	}
	if _, err := s.ExperimentRun(ctx, "case-c"); !errors.Is(err, ErrNotFound) {
		t.Fatal("failed bulk insert left a partial case", err)
	}
	var wg sync.WaitGroup
	results := make(chan string, 4)
	failures := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			run, found, err := s.ClaimExperimentRun(ctx, fmt.Sprintf("worker-%d", i))
			if err != nil {
				failures <- err
				return
			}
			if found {
				results <- run.ID
			}
		}(i)
	}
	wg.Wait()
	close(results)
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	seen := map[string]bool{}
	for id := range results {
		if seen[id] {
			t.Fatal("one lease claimed twice", id)
		}
		seen[id] = true
	}
	if len(seen) != 2 {
		t.Fatal("lost queued cases", seen)
	}
	suites, err := s.ExperimentSuites(ctx)
	if err != nil || len(suites) != 1 || suites[0].Counts["running"] != 2 {
		t.Fatal(suites, err)
	}
	first, _ := s.ExperimentRun(ctx, "case-a")
	second, _ := s.ExperimentRun(ctx, "case-b")
	if err = s.ControlExperimentRun(ctx, second.ID, "pause"); err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseExperimentWorker(ctx, first.LeaseOwner); err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseExperimentWorker(ctx, second.LeaseOwner); err != nil {
		t.Fatal(err)
	}
	resumed, found, err := s.ClaimExperimentRun(ctx, "restart-worker")
	if err != nil || !found || resumed.ID != first.ID || resumed.Checkpoint.Sequence != 0 || resumed.Version <= first.Version {
		t.Fatal("graceful worker release lost continuation", resumed, found, err)
	}
	stillPaused, _ := s.ExperimentRun(ctx, second.ID)
	if stillPaused.Status != "paused" {
		t.Fatal("worker shutdown overwrote user pause")
	}
}

func TestExperimentZeroStepResourceLimitChunkIsSealed(t *testing.T) {
	s, _ := maintenanceStore(t)
	ctx := context.Background()
	req := experimentStoreFixture(t, 2)
	req.Limits.MaxTransitions = 1
	req.Limits.ChunkTransitions = 1
	seed := experimentStoreSeed(t, "bounded", "", req)
	if _, err := s.CreateExperimentRun(ctx, seed.ID, req, seed.Checkpoint, seed.Meta); err != nil {
		t.Fatal(err)
	}
	run, found, err := s.ClaimExperimentRun(ctx, "worker-a")
	if err != nil || !found {
		t.Fatal(err)
	}
	cp, first, err := experiment.Advance(ctx, req, run.Checkpoint, 0, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.CommitExperimentChunk(ctx, run.ID, "worker-a", run.Version, cp, first); err != nil {
		t.Fatal(err)
	}
	run, found, err = s.ClaimExperimentRun(ctx, "worker-b")
	if err != nil || !found {
		t.Fatal(err)
	}
	cp, last, err := experiment.Advance(ctx, req, run.Checkpoint, 1, first.Digest, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(last.Steps) != 0 || last.StartSequence != last.EndSequence || cp.Status != "resource_limit" {
		t.Fatal("expected an explicit zero-step terminal resource marker", cp, last)
	}
	if err = s.CommitExperimentChunk(ctx, run.ID, "worker-b", run.Version, cp, last); err != nil {
		t.Fatal(err)
	}
	stored, _ := s.ExperimentRun(ctx, run.ID)
	if stored.Status != "resource_limit" || stored.Checkpoint.Sequence != 1 || stored.ChunkCount != 2 || stored.Checkpoint.Passed {
		t.Fatal("resource limit became a scheduling verdict", stored)
	}
}

func TestExperimentSuiteControlsFenceWorkersAndPreserveCompletedCases(t *testing.T) {
	s, _ := maintenanceStore(t)
	ctx := context.Background()
	req := experimentStoreFixture(t, 1)
	entries := []ExperimentRunSeed{}
	for _, id := range []string{"a-completed", "b-leased", "c-queued", "d-paused"} {
		entries = append(entries, experimentStoreSeed(t, id, "controlled-suite", req))
	}
	if _, err := s.CreateExperimentBatch(ctx, "controlled-suite", "Suite controls", req.Definition, entries, nil); err != nil {
		t.Fatal(err)
	}
	done, found, err := s.ClaimExperimentRun(ctx, "completed-worker")
	if err != nil || !found || done.ID != "a-completed" {
		t.Fatal(done, found, err)
	}
	cp, chunk, err := experiment.Advance(ctx, req, done.Checkpoint, 0, "", experimentStoreReader(s, done.ID))
	if err != nil || cp.Status != "completed" {
		t.Fatal(cp.Status, err)
	}
	if err = s.CommitExperimentChunk(ctx, done.ID, "completed-worker", done.Version, cp, chunk); err != nil {
		t.Fatal(err)
	}
	completed, err := s.ExperimentRun(ctx, done.ID)
	if err != nil {
		t.Fatal(err)
	}
	leased, found, err := s.ClaimExperimentRun(ctx, "stale-worker")
	if err != nil || !found || leased.ID != "b-leased" {
		t.Fatal(leased, found, err)
	}
	cp, chunk, err = experiment.Advance(ctx, req, leased.Checkpoint, 0, "", experimentStoreReader(s, leased.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ControlExperimentRun(ctx, "d-paused", "pause"); err != nil {
		t.Fatal(err)
	}
	changed, err := s.ControlExperimentSuite(ctx, "controlled-suite", "pause")
	if err != nil || changed != 2 {
		t.Fatal("bulk pause must affect only queued/running", changed, err)
	}
	if err = s.CommitExperimentChunk(ctx, leased.ID, "stale-worker", leased.Version, cp, chunk); !errors.Is(err, ErrExperimentChanged) {
		t.Fatal("bulk pause did not fence old worker", err)
	}
	suite, err := s.ExperimentSuite(ctx, "controlled-suite")
	if err != nil || suite.Counts["paused"] != 3 || suite.Counts["completed"] != 1 {
		t.Fatal(suite.Counts, err)
	}
	paused, _ := s.ExperimentRun(ctx, leased.ID)
	if paused.Checkpoint.Sequence != 0 || paused.ChunkCount != 0 {
		t.Fatal("stale worker changed paused evidence")
	}
	changed, err = s.ControlExperimentSuite(ctx, "controlled-suite", "resume")
	if err != nil || changed != 3 {
		t.Fatal("bulk resume", changed, err)
	}
	active, found, err := s.ClaimExperimentRun(ctx, "cancelled-worker")
	if err != nil || !found {
		t.Fatal(active, found, err)
	}
	changed, err = s.ControlExperimentSuite(ctx, "controlled-suite", "cancel")
	if err != nil || changed != 3 {
		t.Fatal("bulk cancel", changed, err)
	}
	if err = s.FailExperimentRun(ctx, active.ID, "cancelled-worker", active.Version, "failed", "late worker outcome"); !errors.Is(err, ErrExperimentChanged) {
		t.Fatal("worker overwrote bulk cancellation", err)
	}
	for _, action := range []string{"pause", "resume", "cancel"} {
		changed, err = s.ControlExperimentSuite(ctx, "controlled-suite", action)
		if err != nil || changed != 0 {
			t.Fatal("terminal cases changed on repeated bulk control", action, changed, err)
		}
	}
	preserved, err := s.ExperimentRun(ctx, completed.ID)
	if err != nil || !reflect.DeepEqual(preserved, completed) {
		t.Fatal("completed case metadata or proof changed", preserved, err)
	}
	suite, err = s.ExperimentSuite(ctx, "controlled-suite")
	if err != nil || suite.Counts["completed"] != 1 || suite.Counts["cancelled"] != 3 {
		t.Fatal(suite.Counts, err)
	}
	if _, err = s.ControlExperimentSuite(ctx, "missing-suite", "pause"); !errors.Is(err, ErrNotFound) {
		t.Fatal("missing suite", err)
	}
	if _, err = s.ControlExperimentSuite(ctx, "controlled-suite", "unsupported"); err == nil {
		t.Fatal("unknown bulk action accepted")
	}
}

func TestExperimentStoreUsesAuthoritativeExecutionLimits(t *testing.T) {
	s, _ := maintenanceStore(t)
	ctx := context.Background()
	req := experimentStoreFixture(t, 1)
	req.Limits = experiment.Limits{}
	seed := experimentStoreSeed(t, "normalized", "", req)
	created, err := s.CreateExperimentRun(ctx, seed.ID, req, seed.Checkpoint, seed.Meta)
	if err != nil || created.Limits != experiment.DefaultLimits() {
		t.Fatal("default limits drifted", created.Limits, err)
	}
	for _, limits := range []experiment.Limits{{MaxEvidenceBytes: 9 << 30}, {MaxOperations: 10_000_000_000_001}, {MaxInvocations: 10_000_000_000_001}, {ChunkTransitions: 65}, {MaxTransitions: 10_000_001}} {
		bad := req
		bad.Limits = limits
		if _, err := experiment.NormalizeLimits(limits); err == nil {
			t.Fatal("test budget is not outside the authoritative bounds")
		}
		if _, err = s.CreateExperimentRun(ctx, "rejected-budget", bad, seed.Checkpoint, ExperimentRunMeta{}); err == nil {
			t.Fatal("direct Store bypassed core execution limits", limits)
		}
		if _, err = s.ExperimentRun(ctx, "rejected-budget"); !errors.Is(err, ErrNotFound) {
			t.Fatal("invalid budget left queued work", err)
		}
	}
	bad := seed
	bad.ID = "bad-batch-budget"
	bad.Meta.SuiteID = "bad-budget-suite"
	bad.Request.Limits = experiment.Limits{MaxEvidenceBytes: 9 << 30}
	if _, err = s.CreateExperimentBatch(ctx, "bad-budget-suite", "Invalid budget", req.Definition, []ExperimentRunSeed{bad}, nil); err == nil {
		t.Fatal("bulk Store bypassed core execution limits")
	}
	if _, err = s.ExperimentSuite(ctx, "bad-budget-suite"); !errors.Is(err, ErrNotFound) {
		t.Fatal("invalid bulk limits left suite", err)
	}
	source, err := s.ExperimentDefinition(ctx, req.Definition.Digest)
	if err != nil || !reflect.DeepEqual(source, req.Definition) {
		t.Fatal("limit validation rewrote pinned model metadata", err)
	}
}

func TestExperimentBackupRestoreAndRecognizedLegacyShape(t *testing.T) {
	s, _ := maintenanceStore(t)
	ctx := context.Background()
	project := model.ExampleProject()
	if err := s.SaveProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	req := experimentStoreFixture(t, 2)
	seed := experimentStoreSeed(t, "retained-run", "", req)
	if _, err := s.CreateExperimentRun(ctx, seed.ID, req, seed.Checkpoint, seed.Meta); err != nil {
		t.Fatal(err)
	}
	backup := backupNow(t, s)
	if BackupRowCounts(backup)["experiment_runs"] != 1 {
		t.Fatal("experiments excluded from backup")
	}
	status, _ := s.StudioStatus(ctx)
	if _, err := s.ReplaceStudio(ctx, status.Epoch, backup.ID, nil); err != nil {
		t.Fatal(err)
	}
	empty := backupNow(t, s)
	status, _ = s.StudioStatus(ctx)
	if _, err := s.ReplaceStudio(ctx, status.Epoch, empty.ID, &backup); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExperimentRun(ctx, seed.ID); err != nil {
		t.Fatal("restore lost experiment", err)
	}
	legacy := backup
	legacy.ID = randomStudioID()
	tables := databaseSnapshot{}
	if err := json.Unmarshal([]byte(legacy.Database), &tables); err != nil {
		t.Fatal(err)
	}
	for _, table := range studioTables[len(studioTables)-6:] {
		delete(tables, table.name)
	}
	raw, _ := json.Marshal(tables)
	legacy.Database = string(raw)
	legacy.DatabaseHash = bytesHash(raw)
	legacy.Digest = backupDigest(legacy)
	if err := ValidateStudioBackup(legacy); err != nil {
		t.Fatal("recognized pre-experiment backup rejected", err)
	}
	partial := backup
	partial.ID = randomStudioID()
	var current databaseSnapshot
	_ = json.Unmarshal([]byte(partial.Database), &current)
	delete(current, "experiment_effects")
	raw, _ = json.Marshal(current)
	partial.Database = string(raw)
	partial.DatabaseHash = bytesHash(raw)
	partial.Digest = backupDigest(partial)
	if err := ValidateStudioBackup(partial); err == nil {
		t.Fatal("corrupt partially missing modern snapshot accepted")
	}
	safety := backupNow(t, s)
	status, _ = s.StudioStatus(ctx)
	if _, err := s.ReplaceStudio(ctx, status.Epoch, safety.ID, &legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExperimentRun(ctx, seed.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("legacy restore did not clear only absent new tables", err)
	}
	if _, err := s.Project(ctx, project.ID); err != nil {
		t.Fatal("legacy project lost", err)
	}
}
