package experiment

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

func valueAt(values map[string]model.TypedValue, path string) model.TypedValue {
	parts := strings.Split(path, ".")
	if len(parts) < 1 {
		return model.TypedValue{}
	}
	value := values[parts[0]]
	for _, part := range parts[1:] {
		if value.Type != "record" {
			return model.TypedValue{}
		}
		value = value.Record[part]
	}
	return value
}

func scalarLabel(value model.TypedValue) string {
	switch value.Type {
	case "string":
		if value.String != nil {
			return *value.String
		}
	case "integer":
		if value.Integer != nil {
			return strconv.FormatInt(*value.Integer, 10)
		}
	case "boolean":
		if value.Boolean != nil {
			return strconv.FormatBool(*value.Boolean)
		}
	}
	return ""
}

func identity(value model.TypedValue, fields []string) (string, string, bool) {
	if value.Type != "record" {
		return "", "", false
	}
	values := []model.TypedValue{}
	labels := []string{}
	for _, field := range fields {
		v, ok := value.Record[field]
		if !ok || v.Type == "record" || v.Type == "collection" {
			return "", "", false
		}
		values = append(values, v)
		labels = append(labels, scalarLabel(v))
	}
	return hashJSON(values), strings.Join(labels, " · "), true
}

func integerValue(value model.TypedValue) (int64, bool) {
	if value.Type != "integer" || value.Integer == nil || *value.Integer < 0 || *value.Integer > model.MaxBehaviorInteger {
		return 0, false
	}
	return *value.Integer, true
}

func ownedItems(values map[string]model.TypedValue, slot string) []model.TypedValue {
	value := valueAt(values, slot)
	if value.Type == "record" {
		return []model.TypedValue{value}
	}
	if value.Type == "collection" && value.Collection != nil {
		return *value.Collection
	}
	return nil
}

func extractActivities(p *prepared, owner string, sequence int, step state.StepResult) []Activity {
	activities := []Activity{}
	if step.Status != "committed" {
		return activities
	}
	for _, mapping := range p.lock.Definition.Timeline {
		if mapping.Owner != owner {
			continue
		}
		mappingStart := len(activities)
		before, validBefore := integerValue(valueAt(step.Before, mapping.ClockSlot))
		after, validAfter := integerValue(valueAt(step.After, mapping.ClockSlot))
		if !validBefore || !validAfter || after < before {
			continue
		}
		if mapping.FlagSlot != "" {
			old, value := valueAt(step.Before, mapping.FlagSlot), valueAt(step.After, mapping.FlagSlot)
			if old.Boolean != nil && value.Boolean != nil && !*old.Boolean && *value.Boolean {
				activities = append(activities, Activity{Kind: "flag", Start: after, End: after, Lane: owner, Label: mapping.FlagSlot, Sequence: sequence, Owner: owner})
			}
		}
		// Release/deadline markers originate in newly owned records, not in an
		// idle selector sentinel passed through an eagerly evaluated leaf.
		if mapping.ItemSlot != "" {
			previous := map[string]bool{}
			for _, item := range ownedItems(step.Before, mapping.ItemSlot) {
				key, _, ok := identity(item, mapping.IdentityFields)
				if ok {
					previous[key] = true
				}
			}
			for _, item := range ownedItems(step.After, mapping.ItemSlot) {
				key, label, ok := identity(item, mapping.IdentityFields)
				if !ok || previous[key] {
					continue
				}
				lane := owner
				if value, exists := item.Record[mapping.LaneInput]; exists {
					lane = scalarLabel(value)
				}
				for _, entry := range []struct{ kind, field string }{{"release", mapping.ReleaseField}, {"deadline", mapping.DeadlineField}} {
					if entry.field == "" {
						continue
					}
					at, ok := integerValue(item.Record[entry.field])
					if ok {
						activities = append(activities, Activity{Kind: entry.kind, Start: at, End: at, Lane: lane, ItemKey: key, Label: label, Sequence: sequence, Owner: owner})
					}
				}
			}
		}
		if after == before || step.Decision == nil {
			continue
		}
		enters := map[string]behavior.Event{}
		unclassified := false
		for _, event := range step.Decision.Events {
			if event.Component == nil || !reflect.DeepEqual(*event.Component, mapping.Component) {
				continue
			}
			if event.Kind == "component_enter" {
				enters[event.Path] = event
				continue
			}
			if event.Kind != "component_exit" {
				continue
			}
			enter, ok := enters[event.Path]
			if !ok {
				unclassified = true
				continue
			}
			delete(enters, event.Path)
			activity := event.Outputs[mapping.ActivityOutput]
			if activity.Boolean == nil {
				unclassified = true
				continue
			}
			start := before
			if mapping.StartInput != "" {
				var ok bool
				start, ok = integerValue(enter.Inputs[mapping.StartInput])
				if !ok {
					unclassified = true
					continue
				}
			}
			duration := after - start
			if mapping.DurationInput != "" {
				var ok bool
				duration, ok = integerValue(enter.Inputs[mapping.DurationInput])
				if !ok {
					unclassified = true
					continue
				}
			} else if mapping.Duration > 0 {
				duration = mapping.Duration
			}
			if duration <= 0 || start > model.MaxBehaviorInteger-duration {
				unclassified = true
				continue
			}
			end := start + duration
			if start < before || end > after {
				unclassified = true
				continue
			}
			lane := scalarLabel(enter.Inputs[mapping.LaneInput])
			if lane == "" {
				unclassified = true
				continue
			}
			kind, label, key := "idle", "Idle", "idle"
			if *activity.Boolean {
				var ok bool
				key, label, ok = identity(enter.Inputs[mapping.ItemInput], mapping.IdentityFields)
				if !ok {
					unclassified = true
					continue
				}
				kind = "execution"
			}
			activities = append(activities, Activity{Kind: kind, Start: start, End: end, Lane: lane, ItemKey: key, Label: label, Sequence: sequence, Owner: owner, Path: event.Path})
		}
		if unclassified || len(enters) > 0 {
			kept := activities[:mappingStart]
			for _, activity := range activities[mappingStart:] {
				if activity.Kind != "idle" {
					kept = append(kept, activity)
				}
			}
			activities = kept
		}
	}
	return normalizeIdle(activities)
}

// A false leaf describes that leaf's inactivity, not a free resource if another
// mapped leaf executed there. Keep known work and conservatively leave gaps.
func normalizeIdle(activities []Activity) []Activity {
	type interval struct{ start, end int64 }
	active := map[string][]interval{}
	laneKey := func(a Activity) string { return hashJSON([]string{a.Owner, a.Lane}) }
	for _, activity := range activities {
		if activity.Kind == "execution" {
			key := laneKey(activity)
			active[key] = append(active[key], interval{activity.Start, activity.End})
		}
	}
	for key, spans := range active {
		sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
		merged := []interval{}
		for _, span := range spans {
			if len(merged) > 0 && merged[len(merged)-1].end >= span.start {
				merged[len(merged)-1].end = max(merged[len(merged)-1].end, span.end)
			} else {
				merged = append(merged, span)
			}
		}
		active[key] = merged
	}
	result := []Activity{}
	seenIdle := map[string]bool{}
	for _, activity := range activities {
		if activity.Kind == "idle" {
			spans := active[laneKey(activity)]
			index := sort.Search(len(spans), func(i int) bool { return spans[i].end > activity.Start })
			if index < len(spans) && spans[index].start < activity.End {
				continue
			}
			key := hashJSON([]any{activity.Owner, activity.Lane, activity.Start, activity.End})
			if seenIdle[key] {
				continue
			}
			seenIdle[key] = true
		}
		result = append(result, activity)
	}
	return result
}

// VerifyChunk checks the sealed sequence and checkpoint chain before storage or
// export. It does not replace the transition interpreter's model validation.
func VerifyChunk(chunk Chunk) error {
	if chunk.Index < 0 || chunk.StartSequence < 0 || chunk.EndSequence < chunk.StartSequence || chunk.EndSequence-chunk.StartSequence != len(chunk.Steps) || len(chunk.Steps) > 64 || chunk.Before.Sequence != chunk.StartSequence || chunk.After.Sequence != chunk.EndSequence {
		return fmt.Errorf("invalid experiment chunk sequence")
	}
	if chunk.Before.DefinitionDigest != chunk.After.DefinitionDigest || chunk.Before.InputDigest != chunk.After.InputDigest {
		return fmt.Errorf("chunk changed its immutable provenance")
	}
	if chunk.Index == 0 && chunk.PreviousDigest != "" || chunk.Index > 0 && !digestName.MatchString(chunk.PreviousDigest) {
		return fmt.Errorf("invalid preceding chunk digest")
	}
	for i, step := range chunk.Steps {
		if step.Sequence != chunk.StartSequence+i {
			return fmt.Errorf("chunk step order is invalid")
		}
	}
	if !digestName.MatchString(chunk.Digest) || ChunkDigest(chunk) != chunk.Digest {
		return fmt.Errorf("chunk digest mismatch")
	}
	return nil
}
