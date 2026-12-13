package experiment

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"software-studio/internal/model"
)

func importFixture(t *testing.T) DelimitedImportSpec {
	t.Helper()
	contract := model.DataContract{SchemaVersion: 1, ID: "test.experiment.rows", Version: "1.0.0", Name: "Generic typed rows", Author: "Tests", License: "MIT",
		Records:  []model.DataRecord{{Name: "Row", Fields: []model.DataField{{Name: "id", Type: "string"}, {Name: "order", Type: "integer"}, {Name: "count", Type: "integer"}, {Name: "active", Type: "boolean"}, {Name: "label", Type: "string"}, {Name: "rank", Type: "integer"}}}},
		Entities: []model.DataEntity{{Name: "Rows", Record: "Row", PrimaryKey: []string{"id"}, UniqueKeys: [][]string{}}}, Relationships: []model.DataRelationship{}}
	digest, err := model.DataContractDigest(contract)
	if err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	return DelimitedImportSpec{RecordRef: model.DataTypeRef{ContractID: contract.ID, Version: contract.Version, Digest: digest, Record: "Row"}, DataContracts: []model.DataContractLock{{Contract: contract, Digest: digest}}, Delimiter: ";", Columns: []string{"count", "active", "label"}, GeneratedFields: []GeneratedField{{Field: "id", Kind: "row-id", Prefix: "R", Start: 1}, {Field: "order", Kind: "row-number", Start: 0}}, Defaults: map[string]model.TypedValue{"rank": {Type: "integer", Integer: &zero}}}
}

func mustParseRows(t *testing.T, name, content string, spec DelimitedImportSpec) Dataset {
	t.Helper()
	dataset, err := ParseDelimited(name, []byte(content), spec)
	if err != nil {
		t.Fatal(err)
	}
	return dataset
}

func TestParseDelimitedExactMappingAndStableIdentity(t *testing.T) {
	spec := importFixture(t)
	spec.HasHeader = true
	data := []byte("\xef\xbb\xbfcount;active;label\r\n\n3;true;\"a; b\"\r\n-2;false;hospital é\r\n")
	dataset, err := ParseDelimited("suite/group/input.csv", data, spec)
	if err != nil {
		t.Fatal(err)
	}
	if dataset.RowCount != 2 || dataset.Name != "suite/group/input.csv" || dataset.SourceDigest != rawDigest(data) {
		t.Fatalf("wrong dataset metadata: %+v", dataset)
	}
	rows := *dataset.Values.Collection
	if *rows[0].Record["id"].String != "R1" || *rows[1].Record["id"].String != "R2" || *rows[1].Record["order"].Integer != 1 || *rows[0].Record["label"].String != "a; b" || *rows[1].Record["active"].Boolean {
		t.Fatalf("wrong typed fields: %+v", rows)
	}
	if *rows[0].RecordRef != spec.RecordRef || *dataset.Values.RecordRef != spec.RecordRef {
		t.Fatal("lost exact nominal record identity")
	}
	*spec.Defaults["rank"].Integer = 99
	spec.RecordRef.Record = "Changed"
	if *rows[0].Record["rank"].Integer != 0 || rows[0].RecordRef.Record != "Row" {
		t.Fatal("import retained mutable pointers into its configuration")
	}
	again := mustParseRows(t, dataset.Name, string(data), importFixtureWithHeader(t))
	if dataset.Digest != again.Digest || dataset.SourceDigest != again.SourceDigest {
		t.Fatal("same source and exact schema produced unstable digests")
	}
}

func importFixtureWithHeader(t *testing.T) DelimitedImportSpec {
	spec := importFixture(t)
	spec.HasHeader = true
	return spec
}

func TestParseDelimitedRejectsMalformedAndAmbiguousInputs(t *testing.T) {
	tests := []struct {
		name, filename, content string
		change                  func(*DelimitedImportSpec)
		limit                   bool
	}{
		{name: "missing field", content: "1;true;x", change: func(s *DelimitedImportSpec) { delete(s.Defaults, "rank") }},
		{name: "duplicate mapping", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.Columns[1] = "count" }},
		{name: "unknown mapping", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.Columns[0] = "absent" }},
		{name: "wrong default", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.Defaults["rank"] = stringInput("0") }},
		{name: "unrecognized identity", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.RecordRef.Digest = strings.Repeat("0", 64) }},
		{name: "changed embedded lock", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.DataContracts[0].Contract.Name = "Changed" }},
		{name: "invalid utf8", content: "1;true;\xff"},
		{name: "wrong column count", content: "1;true;x;extra"},
		{name: "missing numeric cell", content: ";true;x"},
		{name: "float coercion", content: "1.0;true;x"},
		{name: "unsafe integer", content: "9007199254740992;true;x"},
		{name: "boolean coercion", content: "1;1;x"},
		{name: "broken quote", content: "1;true;\"x"},
		{name: "no rows", content: "\n"},
		{name: "header only", content: "count;active;label", change: func(s *DelimitedImportSpec) { s.HasHeader = true }},
		{name: "mismatched header", content: "number;active;label\n1;true;x", change: func(s *DelimitedImportSpec) { s.HasHeader = true }},
		{name: "generated overflow", content: "1;true;x\n1;true;y", change: func(s *DelimitedImportSpec) { s.GeneratedFields[1].Start = model.MaxBehaviorInteger }},
		{name: "wrong generator type", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.GeneratedFields[1].Kind = "row-id" }},
		{name: "double source", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.Defaults["count"] = s.Defaults["rank"] }},
		{name: "multi delimiter", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.Delimiter = ";;" }},
		{name: "quote delimiter", content: "1;true;x", change: func(s *DelimitedImportSpec) { s.Delimiter = "\"" }},
		{name: "unsafe relative path", filename: "a/../rows.csv", content: "1;true;x"},
		{name: "absolute path", filename: "/rows.csv", content: "1;true;x"},
		{name: "windows path", filename: "C:\\rows.csv", content: "1;true;x"},
		{name: "row limit", content: strings.Repeat("1;true;x\n", model.MaxCollectionItems+1), limit: true},
		{name: "typed collection byte limit", content: strings.Repeat("1;true;"+strings.Repeat("x", 1000)+"\n", 100), limit: true},
		{name: "byte limit", content: strings.Repeat("x", MaxDatasetBytes+1), limit: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spec := importFixture(t)
			if test.change != nil {
				test.change(&spec)
			}
			filename := test.filename
			if filename == "" {
				filename = "rows.csv"
			}
			_, err := ParseDelimited(filename, []byte(test.content), spec)
			want := ErrInvalidInput
			if test.limit {
				want = ErrInputLimit
			}
			if !errors.Is(err, want) {
				t.Fatalf("expected %v, got %v", want, err)
			}
		})
	}
}

type archiveEntry struct {
	name string
	text string
	mode os.FileMode
}

func makeArchive(t *testing.T, entries ...archiveEntry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		if entry.mode != 0 {
			header.SetMode(entry.mode)
		}
		file, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(entry.text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestImportZIPIsSortedAtomicAndDoesNotFlattenPaths(t *testing.T) {
	spec := importFixture(t)
	data := makeArchive(t, archiveEntry{name: "cases/", mode: os.ModeDir | 0755}, archiveEntry{name: "cases/z/rows", text: "2;false;z"}, archiveEntry{name: "cases/a/rows", text: "1;true;a"})
	datasets, err := ImportDataset("suite.zip", data, spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(datasets) != 2 || datasets[0].Name != "cases/a/rows" || datasets[1].Name != "cases/z/rows" || *(*datasets[1].Values.Collection)[0].Record["id"].String != "R1" {
		t.Fatalf("paths, order, or per-dataset identity changed: %+v", datasets)
	}
	plain, err := ImportDataset("one.csv", []byte("1;true;a"), spec)
	if err != nil || len(plain) != 1 {
		t.Fatalf("plain import: %v", err)
	}
	magic, err := ImportDataset("uploaded.bin", data, spec)
	if err != nil || len(magic) != 2 {
		t.Fatalf("ZIP signature detection: %v", err)
	}
	bad := makeArchive(t, archiveEntry{name: "a", text: "1;true;a"}, archiveEntry{name: "z", text: "bad"})
	partial, err := ImportDataset("bad.zip", bad, spec)
	if err == nil || partial != nil {
		t.Fatal("malformed archive yielded a partial import")
	}
}

func TestImportZIPRejectsUnsafePathsBombsAndLimits(t *testing.T) {
	for _, name := range []string{"../rows", "a/../rows", "/rows", "C:/rows", "a\\rows", "a//rows", "a/./rows", "bad\x00name", "bad\xffname"} {
		t.Run(fmt.Sprintf("path-%q", name), func(t *testing.T) {
			_, err := ImportDataset("suite.zip", makeArchive(t, archiveEntry{name: name, text: "1;true;x"}), importFixture(t))
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("unsafe path accepted: %v", err)
			}
		})
	}
	tests := []struct {
		name    string
		entries []archiveEntry
		want    error
	}{
		{"duplicate", []archiveEntry{{name: "same", text: "1;true;x"}, {name: "same", text: "2;true;y"}}, ErrInvalidInput},
		{"file directory collision", []archiveEntry{{name: "same", text: "1;true;x"}, {name: "same/", mode: os.ModeDir | 0755}}, ErrInvalidInput},
		{"symlink", []archiveEntry{{name: "link", text: "target", mode: os.ModeSymlink | 0777}}, ErrInvalidInput},
		{"no datasets", []archiveEntry{{name: "only/", mode: os.ModeDir | 0755}}, ErrInvalidInput},
		{"compression bomb", []archiveEntry{{name: "bomb", text: strings.Repeat("0", MaxDatasetBytes)}}, ErrInputLimit},
		{"expanded file limit", []archiveEntry{{name: "large", text: strings.Repeat("x", MaxDatasetBytes+1)}}, ErrInputLimit},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ImportDataset("suite.zip", makeArchive(t, test.entries...), importFixture(t))
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v got %v", test.want, err)
			}
		})
	}
	entries := []archiveEntry{}
	for i := 0; i <= MaxDatasets; i++ {
		entries = append(entries, archiveEntry{name: fmt.Sprintf("row-%03d", i), text: "1;true;x"})
	}
	if _, err := ImportDataset("suite.zip", makeArchive(t, entries...), importFixture(t)); !errors.Is(err, ErrInputLimit) {
		t.Fatalf("dataset count cap: %v", err)
	}
	if _, err := ImportDataset("broken.zip", []byte("not a zip"), importFixture(t)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("malformed ZIP: %v", err)
	}
	if _, err := ImportDataset("large.zip", make([]byte, MaxImportBytes+1), importFixture(t)); !errors.Is(err, ErrInputLimit) {
		t.Fatalf("compressed upload byte cap: %v", err)
	}
	entries = nil
	for i := 0; i <= MaxArchiveEntries; i++ {
		entries = append(entries, archiveEntry{name: fmt.Sprintf("dir-%04d/", i), mode: os.ModeDir | 0755})
	}
	if _, err := ImportDataset("entries.zip", makeArchive(t, entries...), importFixture(t)); !errors.Is(err, ErrInputLimit) {
		t.Fatalf("archive entry cap: %v", err)
	}
}

func TestImportZIPChecksIntegrityAndExpandedTotalBeforeParsing(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.CreateHeader(&zip.FileHeader{Name: "rows", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte("1;true;unique-crc-token"))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	corrupt := buffer.Bytes()
	position := bytes.Index(corrupt, []byte("unique-crc-token"))
	if position < 0 {
		t.Fatal("test ZIP did not contain its stored payload")
	}
	corrupt[position] = 'X'
	if _, err := ImportDataset("corrupt.zip", corrupt, importFixture(t)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("CRC mismatch accepted: %v", err)
	}
	buffer.Reset()
	writer = zip.NewWriter(&buffer)
	// Deliberately invalid deflate payloads need not be opened: metadata alone
	// must reject the total size before any member's parsing/decompression.
	for i := 0; i <= MaxExpandedBytes/MaxDatasetBytes; i++ {
		file, err := writer.CreateRaw(&zip.FileHeader{Name: fmt.Sprintf("entry-%d", i), Method: zip.Deflate, UncompressedSize64: MaxDatasetBytes, CompressedSize64: 8192})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = file.Write(make([]byte, 8192))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportDataset("total.zip", buffer.Bytes(), importFixture(t)); !errors.Is(err, ErrInputLimit) || !strings.Contains(err.Error(), "expanded bytes") {
		t.Fatalf("expanded total not checked before entry parsing: %v", err)
	}
}

func batchFixture(t *testing.T) ([]Dataset, BatchContext) {
	t.Helper()
	spec := importFixture(t)
	return []Dataset{mustParseRows(t, "group/a", "1;true;a", spec), mustParseRows(t, "group/b", "2;false;b", spec)}, BatchContext{DefinitionDigest: strings.Repeat("a", 64), DataContracts: spec.DataContracts, Pins: map[string]string{"machine": strings.Repeat("b", 64)}}
}

func integerInput(n int64) model.TypedValue { return model.TypedValue{Type: "integer", Integer: &n} }

func TestExpandBatchCartesianDeterministicPinnedAndIsolated(t *testing.T) {
	datasets, context := batchFixture(t)
	base := map[string]model.TypedValue{"policy": stringInput("original"), "seed": integerInput(7)}
	axes := []MatrixAxis{{Name: "policy", Values: []model.TypedValue{stringInput("P1"), stringInput("P2")}}, {Name: "cores", Values: []model.TypedValue{integerInput(1), integerInput(2), integerInput(3)}}}
	cases, err := ExpandBatch(datasets, "rows", base, axes, context)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 12 || cases[0].Dataset != "group/a" || *cases[0].Inputs["policy"].String != "P1" || *cases[3].Inputs["policy"].String != "P2" || *cases[5].Inputs["cores"].Integer != 3 || cases[6].Dataset != "group/b" {
		t.Fatal("unexpected Cartesian order or values")
	}
	seen := map[string]bool{}
	for _, item := range cases {
		if seen[item.ID] || item.InputDigest != contentDigest(item.Inputs) || item.Context.DefinitionDigest != context.DefinitionDigest || item.SourceDigest != datasets[0].SourceDigest && item.SourceDigest != datasets[1].SourceDigest {
			t.Fatal("case identity or provenance is invalid")
		}
		seen[item.ID] = true
		if len(item.Context.DataContracts) != 0 || item.Context.Pins["data:"+context.DataContracts[0].Contract.ID+"@1.0.0"] != context.DataContracts[0].Digest {
			t.Fatal("case must retain exact data pins without duplicating contract bodies")
		}
	}
	again, err := ExpandBatch(datasets, "rows", base, axes, context)
	if err != nil || cases[11].ID != again[11].ID {
		t.Fatal("same matrix is not deterministic")
	}
	*cases[0].Inputs["cores"].Integer = 123
	*(*cases[0].Inputs["rows"].Collection)[0].Record["id"].String = "changed"
	cases[0].Context.Pins["machine"] = "changed"
	if *cases[1].Inputs["cores"].Integer != 2 || *(*cases[1].Inputs["rows"].Collection)[0].Record["id"].String != "R1" || context.Pins["machine"] == "changed" || *(*datasets[0].Values.Collection)[0].Record["id"].String != "R1" {
		t.Fatal("matrix cases alias inputs or pin context")
	}
	context.Pins["machine"] = strings.Repeat("c", 64)
	repinned, err := ExpandBatch(datasets, "rows", base, axes, context)
	if err != nil || repinned[0].ID == again[0].ID || repinned[0].InputDigest != again[0].InputDigest {
		t.Fatal("repinning must change case identity without changing typed inputs")
	}
}

func TestExpandBatchRejectsMalformedAndOverCapacityMatrices(t *testing.T) {
	tests := []struct {
		name   string
		change func(*[]Dataset, *map[string]model.TypedValue, *[]MatrixAxis, *BatchContext)
		want   error
	}{
		{"empty datasets", func(d *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) { *d = nil }, ErrInputLimit},
		{"duplicate dataset", func(d *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			(*d)[1] = (*d)[0]
		}, ErrInvalidInput},
		{"tampered dataset", func(d *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			(*d)[0].Digest = strings.Repeat("0", 64)
		}, ErrInvalidInput},
		{"wrong row count", func(d *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			(*d)[0].RowCount = 10
		}, ErrInvalidInput},
		{"missing source identity", func(d *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			(*d)[0].SourceDigest = ""
		}, ErrInvalidInput},
		{"unpinned definition", func(_ *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, c *BatchContext) {
			c.DefinitionDigest = "latest"
		}, ErrInvalidInput},
		{"invalid extra pin", func(_ *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, c *BatchContext) {
			c.Pins["machine"] = "latest"
		}, ErrInvalidInput},
		{"conflicting data pin", func(_ *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, c *BatchContext) {
			c.Pins["data:"+c.DataContracts[0].Contract.ID+"@1.0.0"] = strings.Repeat("0", 64)
		}, ErrInvalidInput},
		{"missing exact contracts", func(_ *[]Dataset, _ *map[string]model.TypedValue, _ *[]MatrixAxis, c *BatchContext) {
			c.DataContracts = nil
		}, ErrInvalidInput},
		{"empty axis", func(_ *[]Dataset, _ *map[string]model.TypedValue, a *[]MatrixAxis, _ *BatchContext) {
			(*a)[0].Values = nil
		}, ErrInvalidInput},
		{"duplicate axis", func(_ *[]Dataset, _ *map[string]model.TypedValue, a *[]MatrixAxis, _ *BatchContext) {
			*a = append(*a, (*a)[0])
		}, ErrInvalidInput},
		{"dataset axis", func(_ *[]Dataset, _ *map[string]model.TypedValue, a *[]MatrixAxis, _ *BatchContext) {
			(*a)[0].Name = "rows"
		}, ErrInvalidInput},
		{"duplicate axis value", func(_ *[]Dataset, _ *map[string]model.TypedValue, a *[]MatrixAxis, _ *BatchContext) {
			(*a)[0].Values = append((*a)[0].Values, (*a)[0].Values[0])
		}, ErrInvalidInput},
		{"mixed axis type", func(_ *[]Dataset, _ *map[string]model.TypedValue, a *[]MatrixAxis, _ *BatchContext) {
			(*a)[0].Values = append((*a)[0].Values, integerInput(1))
		}, ErrInvalidInput},
		{"changed base type", func(_ *[]Dataset, b *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			(*b)["policy"] = integerInput(1)
		}, ErrInvalidInput},
		{"invalid base", func(_ *[]Dataset, b *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			(*b)["bad name"] = integerInput(1)
		}, ErrInvalidInput},
		{"case count", func(_ *[]Dataset, _ *map[string]model.TypedValue, a *[]MatrixAxis, _ *BatchContext) {
			(*a)[0].Values = make([]model.TypedValue, MaxBatchCases)
		}, ErrInputLimit},
		{"input count", func(_ *[]Dataset, b *map[string]model.TypedValue, _ *[]MatrixAxis, _ *BatchContext) {
			for i := 0; i < 16; i++ {
				(*b)[fmt.Sprintf("v%d", i)] = integerInput(1)
			}
		}, ErrInputLimit},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			datasets, context := batchFixture(t)
			base := map[string]model.TypedValue{}
			axes := []MatrixAxis{{Name: "policy", Values: []model.TypedValue{stringInput("one")}}}
			test.change(&datasets, &base, &axes, &context)
			cases, err := ExpandBatch(datasets, "rows", base, axes, context)
			if !errors.Is(err, test.want) || cases != nil {
				t.Fatalf("want atomic %v, got %v (%d cases)", test.want, err, len(cases))
			}
		})
	}
}

func TestExpandBatchRejectsExpandedBytesBeforeCloningCases(t *testing.T) {
	spec := importFixture(t)
	dataset := mustParseRows(t, "large-0", strings.Repeat("1;true;"+strings.Repeat("x", 100)+"\n", 60), spec)
	datasets := make([]Dataset, 8)
	for i := range datasets {
		datasets[i] = dataset
		datasets[i].Name = fmt.Sprintf("large-%d", i)
	}
	values := make([]model.TypedValue, 1024)
	for i := range values {
		values[i] = integerInput(int64(i))
	}
	context := BatchContext{DefinitionDigest: strings.Repeat("a", 64), DataContracts: spec.DataContracts}
	cases, err := ExpandBatch(datasets, "rows", nil, []MatrixAxis{{Name: "index", Values: values}}, context)
	if !errors.Is(err, ErrInputLimit) || !strings.Contains(err.Error(), "expanded case bytes") || cases != nil {
		t.Fatalf("large expanded matrix was not rejected atomically: %v", err)
	}
}

func TestExpandBatchTargetsScalarRecordFieldsWithoutLosingIdentity(t *testing.T) {
	datasets, context := batchFixture(t)
	request := cloneInput((*datasets[0].Values.Collection)[0])
	base := map[string]model.TypedValue{"request": request}
	axes := []MatrixAxis{{Name: "request.count", Values: []model.TypedValue{integerInput(2), integerInput(3)}}, {Name: "request.label", Values: []model.TypedValue{stringInput("x"), stringInput("y")}}}
	cases, err := ExpandBatch(datasets[:1], "rows", base, axes, context)
	if err != nil || len(cases) != 4 {
		t.Fatalf("record-field matrix: %v", err)
	}
	if *cases[3].Inputs["request"].Record["count"].Integer != 3 || *cases[3].Inputs["request"].Record["label"].String != "y" || *cases[3].Inputs["request"].RecordRef != *request.RecordRef || *base["request"].Record["count"].Integer != 1 {
		t.Fatal("record-field axes lost identity or changed base inputs")
	}
	for _, bad := range [][]MatrixAxis{
		{{Name: "request.absent", Values: []model.TypedValue{integerInput(1)}}},
		{{Name: "request", Values: []model.TypedValue{request}}, {Name: "request.count", Values: []model.TypedValue{integerInput(1)}}},
		{{Name: "request.count.deep", Values: []model.TypedValue{integerInput(1)}}},
		{{Name: "rows.count", Values: []model.TypedValue{integerInput(1)}}},
	} {
		if _, err := ExpandBatch(datasets[:1], "rows", base, bad, context); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("invalid/overlapping field axes accepted: %+v: %v", bad, err)
		}
	}
}
