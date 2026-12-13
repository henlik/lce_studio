package componentdesign

import (
	"fmt"
	"strings"
)

const (
	MaxFlowNodes = 64
	MaxFlowEdges = 128
)

// flowStructure checks malformed references globally, including definitions not
// selected for preparation. Incomplete but well-formed designs remain saveable.
func (a *analyzer) flowStructure(d Definition, path string) {
	if d.Flow == nil {
		return
	}
	f := d.Flow
	if len(f.Nodes) > MaxFlowNodes || len(f.Edges) > MaxFlowEdges {
		a.add("draft", path, "Control-flow design exceeds 64 nodes or 128 edges")
		return
	}
	children := map[string]bool{}
	for _, c := range d.Children {
		children[c.ID] = true
	}
	nodes := map[string]bool{}
	for i, n := range f.Nodes {
		at := fmt.Sprintf("%s.nodes[%d]", path, i)
		if !localID.MatchString(n.ID) || nodes[n.ID] {
			a.add("draft", at+".id", "Use unique safe local flow node IDs")
		}
		nodes[n.ID] = true
		switch n.Kind {
		case "start", "component", "decision", "wait", "end":
		default:
			a.add("draft", at+".kind", "Choose start, component, decision, wait or end")
		}
		if !text(n.Label, 200, false) {
			a.add("draft", at+".label", "Flow node labels must be valid text within 200 bytes")
		}
		if n.ChildID != "" && (n.Kind != "component" || !children[n.ChildID]) {
			a.add("draft", at+".childId", "Only component flow nodes may reference an owned child occurrence")
		}
	}
	if f.Entry != "" && !nodes[f.Entry] {
		a.add("draft", path+".entry", "Flow entry must reference a local flow node")
	}
	edges := map[string]bool{}
	for i, e := range f.Edges {
		at := fmt.Sprintf("%s.edges[%d]", path, i)
		if !localID.MatchString(e.ID) || edges[e.ID] {
			a.add("draft", at+".id", "Use unique safe local flow edge IDs")
		}
		edges[e.ID] = true
		if !nodes[e.Source] {
			a.add("draft", at+".source", "Flow edge source must reference a local flow node")
		}
		if !nodes[e.Target] {
			a.add("draft", at+".target", "Flow edge target must reference a local flow node")
		}
		switch e.Kind {
		case "", "sequence", "branch", "repeat", "interrupt":
		default:
			a.add("draft", at+".kind", "Choose sequence, branch, repeat or interrupt")
		}
		if !text(e.Label, 200, false) {
			a.add("draft", at+".label", "Flow edge labels must be valid text within 200 bytes")
		}
	}
}

func (a *analyzer) checkFlow(d Definition) {
	if d.Flow == nil {
		return
	}
	f, path := d.Flow, a.path(d.ID)+".flow"
	a.add("run", path, "Authored control flow is a design walkthrough; execution through the pure component adapter is not supported")
	if f.Entry == "" {
		a.add("publish", path+".entry", "Choose the start node as the flow entry")
	}
	nodes := map[string]FlowNode{}
	indices := map[string]int{}
	forward, backward := map[string][]string{}, map[string][]string{}
	ordinary := map[string][]FlowEdge{}
	allOutgoing := map[string]int{}
	acyclic := map[string][]string{}
	indegree := map[string]int{}
	starts, ends := []string{}, []string{}
	for i, n := range f.Nodes {
		nodes[n.ID], indices[n.ID] = n, i
		indegree[n.ID] = 0
		at := fmt.Sprintf("%s.nodes[%d]", path, i)
		if strings.TrimSpace(n.Label) == "" {
			a.add("publish", at+".label", "Give the flow node a readable responsibility or condition")
		}
		if n.Kind == "start" {
			starts = append(starts, n.ID)
		}
		if n.Kind == "end" {
			ends = append(ends, n.ID)
		}
		if n.Kind == "component" && n.ChildID == "" {
			a.add("publish", at+".childId", "Select an owned child occurrence for this component call")
		}
	}
	for _, e := range f.Edges {
		forward[e.Source] = append(forward[e.Source], e.Target)
		backward[e.Target] = append(backward[e.Target], e.Source)
		allOutgoing[e.Source]++
		if e.Kind != "interrupt" {
			ordinary[e.Source] = append(ordinary[e.Source], e)
		}
		if e.Kind != "interrupt" && e.Kind != "repeat" {
			acyclic[e.Source] = append(acyclic[e.Source], e.Target)
			indegree[e.Target]++
		}
	}
	if len(starts) != 1 {
		a.add("publish", path+".nodes", "Include exactly one start node")
	}
	if n, ok := nodes[f.Entry]; ok && n.Kind != "start" {
		a.add("publish", path+".entry", "Flow entry must be the start node")
	}
	if len(ends) == 0 {
		a.add("publish", path+".nodes", "Include an explicit end outcome")
	}
	for _, n := range f.Nodes {
		at := fmt.Sprintf("%s.nodes[%d]", path, indices[n.ID])
		exits := ordinary[n.ID]
		switch n.Kind {
		case "start", "component", "wait":
			if len(exits) != 1 {
				a.add("publish", at, "Start, component and wait nodes need exactly one non-interrupt continuation")
			}
		case "decision":
			if len(exits) < 2 {
				a.add("publish", at, "A decision needs at least two labeled outcomes")
			}
			labels := map[string]bool{}
			for _, e := range exits {
				label := strings.TrimSpace(e.Label)
				if label == "" || labels[label] {
					a.add("publish", at, "Decision outcome labels must be nonempty and unique")
				}
				labels[label] = true
			}
		case "end":
			if allOutgoing[n.ID] != 0 {
				a.add("publish", at, "End outcomes cannot have outgoing edges")
			}
		}
	}
	if f.Entry != "" {
		reached := flowReach([]string{f.Entry}, forward)
		for _, n := range f.Nodes {
			if !reached[n.ID] {
				a.add("publish", fmt.Sprintf("%s.nodes[%d]", path, indices[n.ID]), "Connect this node to the flow entry")
			}
		}
	}
	canEnd := flowReach(ends, backward)
	for _, n := range f.Nodes {
		if !canEnd[n.ID] {
			a.add("publish", fmt.Sprintf("%s.nodes[%d]", path, indices[n.ID]), "Provide a path from this node to an explicit end outcome")
		}
	}
	// A bounded Kahn traversal rejects implicit cycles without following paths.
	// Repetition and interruption remain visible semantic edges, not fake wires.
	queue := []string{}
	for _, n := range f.Nodes {
		if indegree[n.ID] == 0 {
			queue = append(queue, n.ID)
		}
	}
	visited := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		visited++
		for _, target := range acyclic[id] {
			indegree[target]--
			if indegree[target] == 0 {
				queue = append(queue, target)
			}
		}
	}
	if visited != len(f.Nodes) {
		a.add("publish", path+".edges", "Control-flow cycles must use an explicit repeat or interrupt edge")
	}
}

func flowReach(entries []string, adjacent map[string][]string) map[string]bool {
	seen := map[string]bool{}
	queue := append([]string{}, entries...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		queue = append(queue, adjacent[id]...)
	}
	return seen
}
