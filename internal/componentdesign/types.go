// Package componentdesign checks editable component hierarchies and lowers the
// supported pure subset into the existing portable behavior engine.
package componentdesign

import (
	"encoding/json"
	"software-studio/internal/model"
)

const MaxDocumentBytes = 2 << 20

type Document struct {
	SchemaVersion int            `json:"schemaVersion"`
	Root          string         `json:"root"`
	Definitions   []Definition   `json:"definitions"`
	Editor        map[string]any `json:"editor,omitempty"`
}
type Definition struct {
	ID          string               `json:"id"`
	Version     string               `json:"version"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Ports       []Port               `json:"ports"`
	Aspects     []Aspect             `json:"aspects"`
	Children    []Child              `json:"children"`
	Connections []Connection         `json:"connections"`
	Flow        *Flow                `json:"flow,omitempty"`
	Tests       []model.BehaviorCase `json:"tests,omitempty"`
	Editor      map[string]any       `json:"editor,omitempty"`
}
type Child struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	DefinitionID string         `json:"definitionId,omitempty"`
	Ports        []Port         `json:"ports,omitempty"`
	Editor       map[string]any `json:"editor,omitempty"`
}
type Aspect struct {
	Slot string          `json:"slot"`
	Kind string          `json:"kind"`
	Body json.RawMessage `json:"body"`
}
type Endpoint struct {
	Child     string `json:"child,omitempty"`
	Slot      string `json:"slot,omitempty"`
	Interface string `json:"interface,omitempty"`
	Port      string `json:"port"`
}
type Port struct {
	Name      string             `json:"name"`
	Direction string             `json:"direction"`
	Type      string             `json:"type"`
	RecordRef *model.DataTypeRef `json:"recordRef,omitempty"`
	Binding   *Endpoint          `json:"binding,omitempty"`
}
type Connection struct {
	ID     string   `json:"id"`
	Source Endpoint `json:"source"`
	Target Endpoint `json:"target"`
}

// Flow is an authored control-flow design between owned child occurrences.
// It describes sequence, choices, waits, repetition and interruption; it is not
// an executable workflow and does not supply guards, effects or runtime proofs.
type Flow struct {
	Entry string     `json:"entry"`
	Nodes []FlowNode `json:"nodes"`
	Edges []FlowEdge `json:"edges"`
}
type FlowNode struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	ChildID string `json:"childId,omitempty"`
}
type FlowEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label,omitempty"`
	Kind   string `json:"kind,omitempty"`
}
type Issue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
	Phase   string `json:"phase"`
}
type Instance struct {
	Path         []string `json:"path"`
	DefinitionID string   `json:"definitionId"`
	Placeholder  bool     `json:"placeholder"`
}
type CheckResult struct {
	DraftValid     bool       `json:"draftValid"`
	ReadyToPublish bool       `json:"readyToPublish"`
	ReadyToRun     bool       `json:"readyToRun"`
	Valid          bool       `json:"valid"`
	Ready          bool       `json:"ready"`
	Issues         []Issue    `json:"issues"`
	Instances      []Instance `json:"instances"`
	DocumentHash   string     `json:"documentHash"`
}
type Preparation struct {
	Check  CheckResult            `json:"check"`
	Bundle *model.ComponentBundle `json:"bundle,omitempty"`
}
