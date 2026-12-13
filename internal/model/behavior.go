package model

type TypedValue struct {
	Type       string                `json:"type"`
	Boolean    *bool                 `json:"boolean,omitempty"`
	Integer    *int64                `json:"integer,omitempty"`
	String     *string               `json:"string,omitempty"`
	RecordRef  *DataTypeRef          `json:"recordRef,omitempty"`
	Record     map[string]TypedValue `json:"record,omitempty"`
	Collection *[]TypedValue         `json:"collection,omitempty"`
}

type BehaviorPort struct {
	Name      string       `json:"name"`
	Type      string       `json:"type"`
	RecordRef *DataTypeRef `json:"recordRef,omitempty"`
}

type BehaviorBinding struct {
	Input   string      `json:"input,omitempty"`
	Node    string      `json:"node,omitempty"`
	Port    string      `json:"port,omitempty"`
	Literal *TypedValue `json:"literal,omitempty"`
}

type BehaviorNode struct {
	Color     string                     `json:"color,omitempty"`
	ID        string                     `json:"id"`
	Op        string                     `json:"op,omitempty"`
	Component *ComponentRef              `json:"component,omitempty"`
	Inputs    map[string]BehaviorBinding `json:"inputs"`
	Position  Position                   `json:"position"`
	RecordRef *DataTypeRef               `json:"recordRef,omitempty"`
	Field     string                     `json:"field,omitempty"`
	Iteration *BehaviorIteration         `json:"iteration,omitempty"`
}

// BehaviorIteration repeats a pinned pure step without introducing a cycle into
// the surrounding dataflow graph. Its finite bound is part of content identity.
// An omitted mode means "until". Fold steps consume an ordered record collection.
type BehaviorIteration struct {
	Mode          string `json:"mode,omitempty"`
	MaxIterations int    `json:"maxIterations"`
	Trace         string `json:"trace,omitempty"`
}

const MaxBehaviorIterations = 64

type Behavior struct {
	Inputs   []BehaviorPort             `json:"inputs"`
	Outputs  []BehaviorPort             `json:"outputs"`
	Nodes    []BehaviorNode             `json:"nodes"`
	Bindings map[string]BehaviorBinding `json:"bindings"`
}

type BehaviorCase struct {
	Name     string                `json:"name"`
	Inputs   map[string]TypedValue `json:"inputs"`
	Expected map[string]TypedValue `json:"expected"`
}

type ComponentBundle struct {
	SchemaVersion int           `json:"schemaVersion"`
	Root          ComponentRef  `json:"root"`
	Packages      []PackageLock `json:"packages"`
}

type PrimitiveSpec struct {
	Op          string         `json:"op"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Inputs      []BehaviorPort `json:"inputs"`
	Outputs     []BehaviorPort `json:"outputs"`
}

const MaxBehaviorInteger int64 = 9007199254740991
