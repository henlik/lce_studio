package componentdesign_test

import (
	"fmt"
	"strings"
	"testing"

	"software-studio/internal/componentdesign"
)

func authoredFlow() *componentdesign.Flow {
	return &componentdesign.Flow{Entry: "start", Nodes: []componentdesign.FlowNode{
		{ID: "start", Kind: "start", Label: "Begin the authored responsibility"},
		{ID: "first", Kind: "component", Label: "Invoke the first owned occurrence", ChildID: "first"},
		{ID: "choice", Kind: "decision", Label: "Did the authored condition hold?"},
		{ID: "retry", Kind: "wait", Label: "Wait for an explicit retry acknowledgement"},
		{ID: "second", Kind: "component", Label: "Invoke the second owned occurrence", ChildID: "second"},
		{ID: "done", Kind: "end", Label: "Responsibility completed"},
		{ID: "interrupted", Kind: "end", Label: "Explicit interruption handoff"},
	}, Edges: []componentdesign.FlowEdge{
		{ID: "begin", Source: "start", Target: "first"},
		{ID: "inspect", Source: "first", Target: "choice", Kind: "sequence"},
		{ID: "accepted", Source: "choice", Target: "second", Kind: "branch", Label: "accepted"},
		{ID: "retryNeeded", Source: "choice", Target: "retry", Kind: "branch", Label: "retry acknowledged"},
		{ID: "repeat", Source: "retry", Target: "first", Kind: "repeat", Label: "try again"},
		{ID: "complete", Source: "second", Target: "done"},
		{ID: "interrupt", Source: "first", Target: "interrupted", Kind: "interrupt", Label: "external emergency indication"},
	}}
}

func flowIssue(check componentdesign.CheckResult, phase string) bool {
	for _, issue := range check.Issues {
		if issue.Phase == phase && strings.Contains(issue.Path, ".flow") {
			return true
		}
	}
	return false
}

func TestAuthoredControlFlowPreservesPublicationButNeverClaimsPureExecution(t *testing.T) {
	document := pureDocument(t)
	before := componentdesign.Prepare(document)
	if !before.Check.ReadyToRun || before.Bundle == nil {
		t.Fatal("pure implementation control must be runnable", before.Check)
	}
	document.Definitions[0].Flow = authoredFlow()
	preparation := componentdesign.Prepare(document)
	check := preparation.Check
	if !check.DraftValid || !check.ReadyToPublish || check.ReadyToRun || preparation.Bundle != nil || !flowIssue(check, "run") {
		t.Fatal("authored sequence, choices, wait, repeat and interrupt must remain a validated design, not executable evidence", check)
	}
	if check.DocumentHash == before.Check.DocumentHash {
		t.Fatal("authored control flow must be semantic content")
	}
	if len(document.Definitions[0].Connections) != 0 {
		t.Fatal("control flow invented a typed value connection")
	}
	document.Root = "test.leaf"
	leaf := componentdesign.Prepare(document)
	if !leaf.Check.ReadyToRun || leaf.Bundle == nil {
		t.Fatal("an unrelated library flow must not block the selected runnable leaf", leaf.Check)
	}
}

func TestMalformedControlFlowIsRejectedIncludingUnusedLibraryDefinitions(t *testing.T) {
	cases := []struct {
		name string
		edit func(*componentdesign.Flow)
	}{
		{"unknown node kind", func(f *componentdesign.Flow) { f.Nodes[0].Kind = "execute" }},
		{"unsafe node identity", func(f *componentdesign.Flow) { f.Nodes[1].ID = "../first" }},
		{"duplicate node identity", func(f *componentdesign.Flow) { f.Nodes[1].ID = f.Nodes[0].ID }},
		{"unknown child occurrence", func(f *componentdesign.Flow) { f.Nodes[1].ChildID = "notOwned" }},
		{"definition instead of child occurrence", func(f *componentdesign.Flow) { f.Nodes[1].ChildID = "test.middle" }},
		{"child reference on decision", func(f *componentdesign.Flow) { f.Nodes[2].ChildID = "first" }},
		{"dangling entry", func(f *componentdesign.Flow) { f.Entry = "absent" }},
		{"dangling source", func(f *componentdesign.Flow) { f.Edges[0].Source = "absent" }},
		{"dangling target", func(f *componentdesign.Flow) { f.Edges[0].Target = "absent" }},
		{"duplicate edge identity", func(f *componentdesign.Flow) { f.Edges[1].ID = f.Edges[0].ID }},
		{"unsafe edge identity", func(f *componentdesign.Flow) { f.Edges[0].ID = "bad/edge" }},
		{"unknown edge kind", func(f *componentdesign.Flow) { f.Edges[0].Kind = "parallel" }},
		{"oversized node label", func(f *componentdesign.Flow) { f.Nodes[1].Label = strings.Repeat("x", 201) }},
		{"invalid edge label", func(f *componentdesign.Flow) { f.Edges[0].Label = "bad\x00label" }},
		{"node budget", func(f *componentdesign.Flow) {
			for len(f.Nodes) <= componentdesign.MaxFlowNodes {
				f.Nodes = append(f.Nodes, componentdesign.FlowNode{ID: fmt.Sprintf("node%d", len(f.Nodes)), Kind: "end", Label: "Bounded node"})
			}
		}},
		{"edge budget", func(f *componentdesign.Flow) {
			for len(f.Edges) <= componentdesign.MaxFlowEdges {
				f.Edges = append(f.Edges, componentdesign.FlowEdge{ID: fmt.Sprintf("edge%d", len(f.Edges)), Source: "start", Target: "first"})
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			document := pureDocument(t)
			document.Root = "test.leaf"
			document.Definitions[0].Flow = authoredFlow()
			tc.edit(document.Definitions[0].Flow)
			check := componentdesign.Prepare(document)
			if check.Check.DraftValid || check.Check.ReadyToPublish || check.Check.ReadyToRun || check.Bundle != nil || !flowIssue(check.Check, "draft") {
				t.Fatal("malformed flow must be rejected even in an unused library definition", check.Check)
			}
		})
	}
}

func TestIncompleteControlFlowRemainsSaveableWithPublicationDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		edit func(*componentdesign.Flow)
	}{
		{"blank flow", func(f *componentdesign.Flow) { *f = componentdesign.Flow{} }},
		{"blank entry", func(f *componentdesign.Flow) { f.Entry = "" }},
		{"nonstart entry", func(f *componentdesign.Flow) { f.Entry = "first" }},
		{"multiple starts", func(f *componentdesign.Flow) { f.Nodes[3].Kind = "start" }},
		{"no end", func(f *componentdesign.Flow) { f.Nodes[5].Kind, f.Nodes[6].Kind = "wait", "wait" }},
		{"missing child selection", func(f *componentdesign.Flow) { f.Nodes[1].ChildID = "" }},
		{"missing node label", func(f *componentdesign.Flow) { f.Nodes[1].Label = "  " }},
		{"disconnected node", func(f *componentdesign.Flow) {
			f.Nodes = append(f.Nodes, componentdesign.FlowNode{ID: "orphan", Kind: "end", Label: "Unconnected outcome"})
		}},
		{"missing outcome label", func(f *componentdesign.Flow) { f.Edges[2].Label = "" }},
		{"duplicate outcome label", func(f *componentdesign.Flow) { f.Edges[3].Label = " accepted " }},
		{"wait without continuation", func(f *componentdesign.Flow) { f.Edges = append(f.Edges[:4], f.Edges[5:]...) }},
		{"implicit loop", func(f *componentdesign.Flow) { f.Edges[4].Kind = "sequence" }},
		{"end with outgoing edge", func(f *componentdesign.Flow) {
			f.Edges = append(f.Edges, componentdesign.FlowEdge{ID: "afterEnd", Source: "done", Target: "first", Kind: "interrupt"})
		}},
		{"unacknowledged parallel continuations", func(f *componentdesign.Flow) {
			f.Edges = append(f.Edges, componentdesign.FlowEdge{ID: "extra", Source: "second", Target: "interrupted"})
		}},
		{"closed repeat loop", func(f *componentdesign.Flow) {
			f.Edges[2].Target = "retry"
			f.Edges = f.Edges[:6]
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			document := pureDocument(t)
			document.Definitions[0].Flow = authoredFlow()
			tc.edit(document.Definitions[0].Flow)
			preparation := componentdesign.Prepare(document)
			check := preparation.Check
			if !check.DraftValid || check.ReadyToPublish || check.ReadyToRun || preparation.Bundle != nil || !flowIssue(check, "publish") {
				t.Fatal("unfinished flow must remain saveable with explicit readiness diagnostics", check)
			}
		})
	}
}

func TestControlFlowSemanticHashIncludesMeaningAndIgnoresOnlyEditorLayout(t *testing.T) {
	document := pureDocument(t)
	document.Definitions[0].Flow = authoredFlow()
	before := componentdesign.Check(document).DocumentHash
	document.Definitions[0].Editor = map[string]any{"flowPositions": map[string]any{"first": map[string]int{"x": 500, "y": 200}}}
	if componentdesign.Check(document).DocumentHash != before {
		t.Fatal("moving authored flow nodes must not change semantic identity")
	}
	document.Definitions[0].Flow.Edges[2].Label = "clinician explicitly accepted"
	if componentdesign.Check(document).DocumentHash == before {
		t.Fatal("changing a flow condition must change semantic identity")
	}
}
