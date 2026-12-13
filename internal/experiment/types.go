package experiment

import (
	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

const Version = "experiment-1"

// Binding has one source and an optional scalar field of an exact record.
type Binding struct {
	Input    string            `json:"input,omitempty"`
	Variable string            `json:"variable,omitempty"`
	Literal  *model.TypedValue `json:"literal,omitempty"`
	Field    string            `json:"field,omitempty"`
}

type Variable struct {
	Name      string             `json:"name"`
	Type      string             `json:"type"`
	RecordRef *model.DataTypeRef `json:"recordRef,omitempty"`
	Initial   model.TypedValue   `json:"initial"`
}

type Call struct {
	Bundle model.ComponentBundle `json:"bundle"`
	Inputs map[string]Binding    `json:"inputs"`
	Assign map[string]string     `json:"assign"`
}

type ForEach struct {
	Values    Binding           `json:"values"`
	ItemInput string            `json:"itemInput"`
	Call      Call              `json:"call"`
	Collect   map[string]string `json:"collect"`
}

type Owner struct {
	ID      string                 `json:"id"`
	Machine model.StateMachineLock `json:"machine"`
	Initial map[string]Binding     `json:"initial"`
}

type Command struct {
	Owner                 string             `json:"owner"`
	Command               string             `json:"command"`
	Inputs                map[string]Binding `json:"inputs"`
	Assign                map[string]string  `json:"assign"`
	RequireCompleteOutput string             `json:"requireCompleteOutput,omitempty"`
}

type Repeat struct {
	Command     Command `json:"command"`
	Until       string  `json:"until"`
	MaxCommands int     `json:"maxCommands"`
}

type Branch struct {
	Variable string `json:"variable"`
	Then     string `json:"then"`
	Else     string `json:"else"`
}

type Node struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Kind     string             `json:"kind"`
	Position model.Position     `json:"position"`
	Call     *Call              `json:"call,omitempty"`
	ForEach  *ForEach           `json:"forEach,omitempty"`
	Owner    *Owner             `json:"owner,omitempty"`
	Command  *Command           `json:"command,omitempty"`
	Repeat   *Repeat            `json:"repeat,omitempty"`
	Outputs  map[string]Binding `json:"outputs,omitempty"`
	Next     string             `json:"next,omitempty"`
	Branch   *Branch            `json:"branch,omitempty"`
}

// TimelineMapping describes evidence, never execution policy. Time inputs on
// each leaf keep activities accurate even when a handler batches microsteps.
type TimelineMapping struct {
	Owner          string             `json:"owner"`
	ClockSlot      string             `json:"clockSlot"`
	Component      model.ComponentRef `json:"component"`
	ActivityOutput string             `json:"activityOutput"`
	ItemInput      string             `json:"itemInput"`
	IdentityFields []string           `json:"identityFields"`
	LaneInput      string             `json:"laneInput"`
	StartInput     string             `json:"startInput,omitempty"`
	DurationInput  string             `json:"durationInput,omitempty"`
	Duration       int64              `json:"duration,omitempty"`
	ItemSlot       string             `json:"itemSlot,omitempty"`
	ReleaseField   string             `json:"releaseField,omitempty"`
	DeadlineField  string             `json:"deadlineField,omitempty"`
	FlagSlot       string             `json:"flagSlot,omitempty"`
}

type Definition struct {
	SchemaVersion int                      `json:"schemaVersion"`
	ID            string                   `json:"id"`
	Version       string                   `json:"version"`
	Name          string                   `json:"name"`
	Description   string                   `json:"description"`
	DataContracts []model.DataContractLock `json:"dataContracts"`
	Inputs        []model.BehaviorPort     `json:"inputs"`
	Outputs       []model.BehaviorPort     `json:"outputs"`
	Variables     []Variable               `json:"variables"`
	Entry         string                   `json:"entry"`
	Nodes         []Node                   `json:"nodes"`
	Timeline      []TimelineMapping        `json:"timeline"`
}

type DefinitionLock struct {
	Definition Definition `json:"definition"`
	Digest     string     `json:"digest"`
}

type Expected struct {
	Outputs map[string]model.TypedValue   `json:"outputs,omitempty"`
	AnyOf   map[string][]model.TypedValue `json:"anyOf,omitempty"`
}

type Limits struct {
	MaxTransitions   int   `json:"maxTransitions"`
	ChunkTransitions int   `json:"chunkTransitions"`
	MaxOperations    int64 `json:"maxOperations"`
	MaxInvocations   int64 `json:"maxInvocations"`
	MaxEvidenceBytes int64 `json:"maxEvidenceBytes"`
}

func DefaultLimits() Limits {
	return Limits{MaxTransitions: 3_000_000, ChunkTransitions: 32, MaxOperations: 1_000_000_000_000, MaxInvocations: 100_000_000_000, MaxEvidenceBytes: 1 << 30}
}

type RunRequest struct {
	Name       string                      `json:"name"`
	Definition DefinitionLock              `json:"definition"`
	Inputs     map[string]model.TypedValue `json:"inputs"`
	Expected   *Expected                   `json:"expected,omitempty"`
	Limits     Limits                      `json:"limits"`
}

type OwnerCheckpoint struct {
	NodeID string                 `json:"nodeId"`
	State  state.StreamCheckpoint `json:"state"`
}

type Checkpoint struct {
	DefinitionDigest string                      `json:"definitionDigest"`
	InputDigest      string                      `json:"inputDigest"`
	Status           string                      `json:"status"`
	Message          string                      `json:"message"`
	NodeID           string                      `json:"nodeId"`
	Sequence         int                         `json:"sequence"`
	Variables        map[string]model.TypedValue `json:"variables"`
	Owners           map[string]OwnerCheckpoint  `json:"owners"`
	Cursors          map[string]int              `json:"cursors"`
	Iterations       map[string]int              `json:"iterations"`
	Outputs          map[string]model.TypedValue `json:"outputs"`
	Operations       int64                       `json:"operations"`
	Invocations      int64                       `json:"invocations"`
	EvidenceBytes    int64                       `json:"evidenceBytes"`
	Verified         bool                        `json:"verified"`
	Passed           bool                        `json:"passed"`
	Issues           []model.ValidationIssue     `json:"issues"`
}

type JournalReceipt struct {
	Owner      string        `json:"owner"`
	InstanceID string        `json:"instanceId"`
	Receipt    state.Receipt `json:"receipt"`
}

type JournalEffect struct {
	Owner  string             `json:"owner"`
	Effect state.EffectIntent `json:"effect"`
}

type Activity struct {
	Kind     string `json:"kind"`
	Start    int64  `json:"start"`
	End      int64  `json:"end"`
	Lane     string `json:"lane"`
	ItemKey  string `json:"itemKey"`
	Label    string `json:"label"`
	Sequence int    `json:"sequence"`
	Owner    string `json:"owner"`
	Path     string `json:"path,omitempty"`
}

type Step struct {
	Sequence    int                         `json:"sequence"`
	NodeID      string                      `json:"nodeId"`
	Name        string                      `json:"name"`
	Kind        string                      `json:"kind"`
	Status      string                      `json:"status"`
	Message     string                      `json:"message,omitempty"`
	Assignments map[string]model.TypedValue `json:"assignments"`
	Owner       string                      `json:"owner,omitempty"`
	State       *state.StepResult           `json:"state,omitempty"`
	Decision    *behavior.Result            `json:"decision,omitempty"`
	Activities  []Activity                  `json:"activities"`
}

type Chunk struct {
	Index          int              `json:"index"`
	StartSequence  int              `json:"startSequence"`
	EndSequence    int              `json:"endSequence"`
	Steps          []Step           `json:"steps"`
	Receipts       []JournalReceipt `json:"receipts"`
	Effects        []JournalEffect  `json:"effects"`
	PreviousDigest string           `json:"previousDigest"`
	Digest         string           `json:"digest"`
	Before         Checkpoint       `json:"before"`
	After          Checkpoint       `json:"after"`
}

type SchedulingExample struct {
	Definition  DefinitionLock              `json:"definition"`
	ImportSpec  DelimitedImportSpec         `json:"importSpec"`
	BaseInputs  map[string]model.TypedValue `json:"baseInputs"`
	Axes        []MatrixAxis                `json:"axes"`
	Description string                      `json:"description"`
	Acceptance  *ReferenceSet               `json:"acceptance,omitempty"`
	Presets     []MatrixPreset              `json:"presets,omitempty"`
}

type ReferenceSet struct {
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	Expectations map[string]Expected `json:"expectations"`
}

type MatrixPreset struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Axes        []MatrixAxis `json:"axes"`
}
