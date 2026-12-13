package behavior

// This generator is test-only. It derives acceptance data from independent
// arithmetic, partitioning and event scheduling, never from Evaluate outputs.
import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"software-studio/internal/model"
)

type projectReferenceExpected struct {
	Outputs map[string]model.TypedValue   `json:"outputs,omitempty"`
	AnyOf   map[string][]model.TypedValue `json:"anyOf,omitempty"`
}
type projectReferenceSet struct {
	Name         string                              `json:"name"`
	Description  string                              `json:"description"`
	Expectations map[string]projectReferenceExpected `json:"expectations"`
}
type referenceTask struct {
	row             int
	o, c, d, period int64
}
type referenceCoreDecision struct{ positive, negative, unsupported bool }

func independentReferenceRTA(tasks []referenceTask, policy string, tighter bool) bool {
	copy := append([]referenceTask{}, tasks...)
	for i := range copy {
		if tighter && copy[i].d > copy[i].period {
			copy[i].d = copy[i].period
		}
		if copy[i].d > copy[i].period {
			return false
		}
	}
	sort.SliceStable(copy, func(i, j int) bool {
		a, b := copy[i], copy[j]
		left, right := a.d, b.d
		if policy == "RM" {
			left, right = a.period, b.period
		}
		if left == right {
			return a.row < b.row
		}
		return left < right
	})
	for i, item := range copy {
		if item.c == 0 {
			continue
		}
		r := item.c
		for {
			next := item.c
			for _, higher := range copy[:i] {
				next += ((r + higher.period - 1) / higher.period) * higher.c
			}
			if next > item.d {
				return false
			}
			if next == r {
				break
			}
			r = next
		}
	}
	return true
}
func independentReferenceDecision(tasks []referenceTask, algorithm string) referenceCoreDecision {
	if len(tasks) == 0 {
		return referenceCoreDecision{positive: true}
	}
	h := int64(1)
	gcd := func(a, b int64) int64 {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}
	same, constrained, implicit := true, true, true
	total := int64(0)
	for _, task := range tasks {
		h = h / gcd(h, task.period) * task.period
		same = same && task.o == tasks[0].o
		constrained = constrained && task.d <= task.period
		implicit = implicit && task.d == task.period
		total += task.c
		if task.c > task.d {
			return referenceCoreDecision{negative: true}
		}
	}
	units := int64(0)
	for _, task := range tasks {
		units += task.c * (h / task.period)
	}
	if units > h {
		return referenceCoreDecision{negative: true}
	}
	if total == 0 {
		return referenceCoreDecision{positive: true}
	}
	if algorithm == "EDF" {
		if implicit || independentReferenceRTA(tasks, "DM", true) {
			return referenceCoreDecision{positive: true}
		}
		return referenceCoreDecision{}
	}
	if constrained {
		if independentReferenceRTA(tasks, algorithm, false) {
			return referenceCoreDecision{positive: true}
		}
		if same {
			return referenceCoreDecision{negative: true}
		}
		return referenceCoreDecision{}
	}
	return referenceCoreDecision{unsupported: !same}
}
func independentReferenceEndpoint(tasks []referenceTask, algorithm string) int64 {
	h := int64(1)
	gcd := func(a, b int64) int64 {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}
	same, constrained := true, true
	maxO, maxD, b := int64(0), int64(0), int64(0)
	for _, task := range tasks {
		h = h / gcd(h, task.period) * task.period
		same = same && task.o == tasks[0].o
		constrained = constrained && task.d <= task.period
		if task.o > maxO {
			maxO = task.o
		}
		if task.d > maxD {
			maxD = task.d
		}
		b += task.c
	}
	if same {
		for {
			next := int64(0)
			for _, task := range tasks {
				next += ((b + task.period - 1) / task.period) * task.c
			}
			if next == b {
				break
			}
			b = next
		}
		if algorithm != "EDF" && constrained && maxD < b {
			b = maxD
		}
		return tasks[0].o + b
	}
	if algorithm == "EDF" {
		return maxO + 2*h
	}
	copy := append([]referenceTask{}, tasks...)
	sort.SliceStable(copy, func(i, j int) bool {
		a, z := copy[i], copy[j]
		left, right := a.period, z.period
		if algorithm == "DM" {
			left, right = a.d, z.d
		}
		if left == right {
			return a.row < z.row
		}
		return left < right
	})
	s := copy[0].o
	for _, task := range copy[1:] {
		delta := s - task.o
		if delta < 0 {
			delta = 0
		}
		s = task.o + ((delta+task.period-1)/task.period)*task.period
	}
	end := s + h
	if other := maxO + 2*h; other < end {
		end = other
	}
	return end
}
func independentReferenceSimulation(tasks []referenceTask, algorithm string, end int64) bool {
	type job struct {
		task                         int
		release, deadline, remaining int64
	}
	jobs := []job{}
	next := make([]int64, len(tasks))
	for i, task := range tasks {
		next[i] = task.o
	}
	now := int64(0)
	for {
		for _, pending := range jobs {
			if pending.remaining > 0 && pending.deadline <= now {
				return false
			}
		}
		if now == end {
			return true
		}
		for i, task := range tasks {
			if next[i] == now {
				if task.c > 0 {
					jobs = append(jobs, job{i, now, now + task.d, task.c})
				}
				next[i] += task.period
			}
		}
		chosen := -1
		before := func(a, b job) bool {
			ta, tb := tasks[a.task], tasks[b.task]
			left, right := ta.period, tb.period
			if algorithm == "DM" {
				left, right = ta.d, tb.d
			} else if algorithm == "EDF" {
				left, right = a.deadline, b.deadline
			}
			if left != right {
				return left < right
			}
			if ta.row != tb.row {
				return ta.row < tb.row
			}
			return a.release < b.release
		}
		for i, pending := range jobs {
			if chosen < 0 || before(pending, jobs[chosen]) {
				chosen = i
			}
		}
		at := end
		for _, release := range next {
			if release < at {
				at = release
			}
		}
		for _, pending := range jobs {
			if pending.deadline < at {
				at = pending.deadline
			}
		}
		if chosen >= 0 && now+jobs[chosen].remaining < at {
			at = now + jobs[chosen].remaining
		}
		if at <= now {
			panic("independent reference oracle did not advance")
		}
		if chosen >= 0 {
			jobs[chosen].remaining -= at - now
		}
		retained := jobs[:0]
		for _, pending := range jobs {
			if pending.remaining > 0 {
				retained = append(retained, pending)
			}
		}
		jobs = retained
		now = at
	}
}

func independentReferenceVerdict(rows [][4]int64, algorithm string, m int64, heuristic, order string, memo map[string]bool) (int64, bool) {
	assigned := []int64{}
	if m == 1 {
		assigned = make([]int64, len(rows))
		for i := range assigned {
			assigned[i] = 1
		}
	} else {
		assigned = independentProjectPartition(rows, m, heuristic, order)
		if assigned == nil {
			return 1, false
		}
	}
	cores := make([][]referenceTask, m)
	for i, row := range rows {
		cores[assigned[i]-1] = append(cores[assigned[i]-1], referenceTask{i + 1, row[0], row[1], row[2], row[3]})
	}
	decisions := make([]referenceCoreDecision, m)
	negative, unsupported := false, false
	for i, tasks := range cores {
		decisions[i] = independentReferenceDecision(tasks, algorithm)
		negative = negative || decisions[i].negative
		unsupported = unsupported || decisions[i].unsupported
	}
	if negative {
		return -1, true
	}
	if unsupported {
		return 2, false
	}
	for i, tasks := range cores {
		if decisions[i].positive {
			continue
		}
		parts := []int64{}
		for _, task := range tasks {
			parts = append(parts, int64(task.row), task.o, task.c, task.d, task.period)
		}
		encoded, _ := json.Marshal(struct {
			Rows      []int64
			Algorithm string
		}{parts, algorithm})
		key := string(encoded)
		feasible, ok := memo[key]
		if !ok {
			feasible = independentReferenceSimulation(tasks, algorithm, independentReferenceEndpoint(tasks, algorithm))
			memo[key] = feasible
		}
		if !feasible {
			return -1, true
		}
	}
	return 0, false
}

func TestSchedulingProjectIndependentReferences(t *testing.T) {
	fixtures := preparationFixtures(t)
	names := []string{}
	for name := range fixtures {
		names = append(names, name)
	}
	sort.Strings(names)
	references := projectReferenceSet{Name: "Supplied scheduling project acceptance", Description: "4320 independent requests: all60 supplied tasksets, RM/DM/EDF,1/2/4cores,FF/NF/BF/WF,andDU/IU. Expected completion and verdict derive from independent exact-utilization packing, critical-instant analysis and course-scoped event scheduling. A negative verdict accepts code3or4 for different valid analytical shortcuts; unsupported true-asynchronous arbitrary FTP scopes use code2. This data is independent of SDL model evaluation.", Expectations: map[string]projectReferenceExpected{}}
	memo := map[string]bool{}
	negativeCount := 0
	for _, name := range names {
		rows := fixtures[name]
		tasks := projectTasks(rows...)
		for _, algorithm := range []string{"RM", "DM", "EDF"} {
			for _, cores := range []int64{1, 2, 4} {
				for _, heuristic := range []string{"FF", "NF", "BF", "WF"} {
					for _, order := range []string{"DU", "IU"} {
						inputs := map[string]model.TypedValue{"tasks": tasks, "request": model.SchedulingProjectRequestValue(algorithm, cores, heuristic, order)}
						encoded, err := json.Marshal(inputs)
						if err != nil {
							t.Fatal(err)
						}
						digest := sha256.Sum256(encoded)
						key := hex.EncodeToString(digest[:])
						code, negative := independentReferenceVerdict(rows, algorithm, cores, heuristic, order, memo)
						truth := true
						expected := projectReferenceExpected{Outputs: map[string]model.TypedValue{"complete": {Type: "boolean", Boolean: &truth}}}
						if negative {
							negativeCount++
							expected.AnyOf = map[string][]model.TypedValue{"exitCode": {integer(3), integer(4)}}
						} else {
							expected.Outputs["exitCode"] = integer(code)
						}
						if _, exists := references.Expectations[key]; exists {
							t.Fatal("duplicate independent request digest", name, algorithm, cores, heuristic, order)
						}
						references.Expectations[key] = expected
					}
				}
			}
		}
	}
	if len(references.Expectations) != 4320 {
		t.Fatal("incomplete acceptance matrix", len(references.Expectations))
	}
	data, err := json.MarshalIndent(references, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	path := filepath.Join("..", "experiment", "fixtures", "scheduling-acceptance.json")
	if os.Getenv("SDL_UPDATE_PROJECT_REFERENCES") == "1" {
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("missing independent reference data; generate with SDL_UPDATE_PROJECT_REFERENCES=1", err)
	}
	if !bytes.Equal(stored, data) {
		t.Fatal("independent scheduling acceptance data is stale; regenerate and review")
	}
	t.Logf("%d independently derived expectations; %d negative alternatives; %d event-oracle subsets; %dbytes", len(references.Expectations), negativeCount, len(memo), len(data))
}
