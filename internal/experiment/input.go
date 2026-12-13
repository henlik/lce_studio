// Package experiment contains generic inputs and execution support for pinned
// engineering experiments. Dataset ingestion never executes domain logic.
package experiment

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"software-studio/internal/model"
)

const (
	MaxDatasets          = 256
	MaxBatchCases        = 8192
	MaxBatchBytes        = 64 << 20
	MaxDatasetBytes      = 1 << 20
	MaxImportBytes       = 8 << 20
	MaxExpandedBytes     = 32 << 20
	MaxArchiveEntries    = 1024
	MaxCompressionRatio  = 200
	compressionAllowance = 64 << 10
)

var (
	ErrInvalidInput = errors.New("invalid experiment input")
	ErrInputLimit   = errors.New("experiment input limit exceeded")
	inputName       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
	digestName      = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

// GeneratedField fills a field from the stable, zero-based data-row position.
// row-number creates Start+position; row-id creates Prefix+decimal(Start+position).
// A header and blank lines do not consume data-row positions.
type GeneratedField struct {
	Field  string `json:"field"`
	Kind   string `json:"kind"`
	Prefix string `json:"prefix,omitempty"`
	Start  int64  `json:"start"`
}

// DelimitedImportSpec explicitly supplies every field of one exact record.
// Columns maps each source column to its target field, in source order. A
// header, when present, must contain those same names in that order. Generated
// fields and Defaults cannot overlap columns or one another.
type DelimitedImportSpec struct {
	RecordRef       model.DataTypeRef           `json:"recordRef"`
	DataContracts   []model.DataContractLock    `json:"dataContracts"`
	Delimiter       string                      `json:"delimiter"`
	Columns         []string                    `json:"columns"`
	HasHeader       bool                        `json:"hasHeader,omitempty"`
	GeneratedFields []GeneratedField            `json:"generatedFields,omitempty"`
	Defaults        map[string]model.TypedValue `json:"defaults,omitempty"`
}

type Dataset struct {
	Name         string           `json:"name"`
	Digest       string           `json:"digest"`
	SourceDigest string           `json:"sourceDigest"`
	Values       model.TypedValue `json:"values"`
	RowCount     int              `json:"rowCount"`
}

type MatrixAxis struct {
	Name   string             `json:"name"`
	Values []model.TypedValue `json:"values"`
}

// BatchContext contains exact immutable identities, not mutable catalog names.
// DataContracts resolves nominal input types; Pins can retain other exact
// identities, such as the selected machine or an acceptance-oracle digest.
type BatchContext struct {
	DefinitionDigest string                   `json:"definitionDigest"`
	DataContracts    []model.DataContractLock `json:"dataContracts,omitempty"`
	Pins             map[string]string        `json:"pins,omitempty"`
}

type BatchCase struct {
	ID            string                      `json:"id"`
	Dataset       string                      `json:"dataset"`
	DatasetDigest string                      `json:"datasetDigest"`
	SourceDigest  string                      `json:"sourceDigest"`
	InputDigest   string                      `json:"inputDigest"`
	Inputs        map[string]model.TypedValue `json:"inputs"`
	Context       BatchContext                `json:"context"`
}

func inputError(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

func limitError(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInputLimit, fmt.Sprintf(format, args...))
}

func contentDigest(v any) string {
	b, _ := json.Marshal(v)
	return rawDigest(b)
}

func rawDigest(b []byte) string {
	d := sha256.Sum256(b)
	return hex.EncodeToString(d[:])
}

func cloneInput[T any](value T) T {
	data, _ := json.Marshal(value)
	var copy T
	_ = json.Unmarshal(data, &copy)
	return copy
}

func axisPath(name string) ([]string, bool) {
	parts := strings.Split(name, ".")
	if len(parts) > 2 {
		return nil, false
	}
	for _, part := range parts {
		if !inputName.MatchString(part) {
			return nil, false
		}
	}
	return parts, true
}

func axisOriginal(base map[string]model.TypedValue, name string) (model.TypedValue, bool) {
	parts, _ := axisPath(name)
	value, exists := base[parts[0]]
	if len(parts) == 2 {
		if !exists || value.Type != "record" {
			return model.TypedValue{}, false
		}
		value, exists = value.Record[parts[1]]
	}
	return value, exists
}

func setAxisInput(inputs map[string]model.TypedValue, name string, value model.TypedValue) {
	parts, _ := axisPath(name)
	if len(parts) == 1 {
		inputs[parts[0]] = value
	} else {
		parent := inputs[parts[0]]
		parent.Record[parts[1]] = value
	}
}

func validateDatasetPath(name string, directory bool) error {
	if directory {
		name = strings.TrimSuffix(name, "/")
	}
	if len(name) == 0 || len(name) > 512 || !utf8.ValidString(name) ||
		strings.ContainsAny(name, "\\:") || strings.HasPrefix(name, "/") || path.Clean(name) != name {
		return inputError("dataset path %q must be a canonical relative path", name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == "." || part == ".." || part == "" {
			return inputError("dataset path %q contains an unsafe segment", name)
		}
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return inputError("dataset path contains a control character")
		}
	}
	return nil
}

func validateInputContracts(locks []model.DataContractLock) error {
	if len(locks) > 32 {
		return limitError("at most 32 data contracts are supported")
	}
	seen := map[string]string{}
	for _, lock := range locks {
		if issues := model.ValidateDataContractLock(lock); len(issues) != 0 {
			return inputError("data contract %s: %s", lock.Contract.ID, issues[0].Message)
		}
		key := lock.Contract.ID + "@" + lock.Contract.Version
		if digest, exists := seen[key]; exists && digest != lock.Digest {
			return inputError("conflicting data contract identity %s", key)
		}
		seen[key] = lock.Digest
	}
	return nil
}

func validateImportSpec(spec DelimitedImportSpec) (model.DataRecord, rune, error) {
	if err := validateInputContracts(spec.DataContracts); err != nil {
		return model.DataRecord{}, 0, err
	}
	record, err := model.ResolveDataRecord(spec.RecordRef, spec.DataContracts)
	if err != nil {
		return model.DataRecord{}, 0, inputError("recordRef: %s", err)
	}
	if utf8.RuneCountInString(spec.Delimiter) != 1 || !utf8.ValidString(spec.Delimiter) {
		return record, 0, inputError("delimiter must contain one Unicode character")
	}
	delimiter, _ := utf8.DecodeRuneInString(spec.Delimiter)
	if delimiter == '\r' || delimiter == '\n' || delimiter == '"' || delimiter == 0 || delimiter == utf8.RuneError {
		return record, 0, inputError("invalid delimiter")
	}
	if len(spec.Columns) == 0 || len(spec.Columns) > 16 || len(spec.GeneratedFields) > 16 || len(spec.Defaults) > 16 {
		return record, 0, inputError("explicit source columns and at most 16 field mappings are required")
	}
	fields := map[string]string{}
	for _, field := range record.Fields {
		fields[field.Name] = field.Type
	}
	seen := map[string]bool{}
	claim := func(name string) error {
		if _, ok := fields[name]; !ok {
			return inputError("mapped field %q is absent from the exact record", name)
		}
		if seen[name] {
			return inputError("field %q has more than one source", name)
		}
		seen[name] = true
		return nil
	}
	for _, column := range spec.Columns {
		if err := claim(column); err != nil {
			return record, 0, err
		}
	}
	for _, generated := range spec.GeneratedFields {
		if err := claim(generated.Field); err != nil {
			return record, 0, err
		}
		if generated.Start < -model.MaxBehaviorInteger || generated.Start > model.MaxBehaviorInteger {
			return record, 0, inputError("generated field %s start is outside the safe integer range", generated.Field)
		}
		if (generated.Kind != "row-number" || fields[generated.Field] != "integer" || generated.Prefix != "") &&
			(generated.Kind != "row-id" || fields[generated.Field] != "string") {
			return record, 0, inputError("generated field %s requires row-number/integer or row-id/string", generated.Field)
		}
		if issues := model.ValidateTypedValue(stringInput(generated.Prefix)); len(issues) != 0 {
			return record, 0, inputError("generated field %s has an invalid prefix", generated.Field)
		}
	}
	for name, value := range spec.Defaults {
		if err := claim(name); err != nil {
			return record, 0, err
		}
		if issues := model.ValidateTypedValue(value); len(issues) != 0 || value.Type != fields[name] {
			return record, 0, inputError("default %s must be a valid %s", name, fields[name])
		}
	}
	for name := range fields {
		if !seen[name] {
			return record, 0, inputError("required field %s has no column, generator, or explicit default", name)
		}
	}
	return record, delimiter, nil
}

func stringInput(value string) model.TypedValue {
	return model.TypedValue{Type: "string", String: &value}
}

func parseInputScalar(text, kind string) (model.TypedValue, error) {
	var value model.TypedValue
	switch kind {
	case "integer":
		n, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
		if err != nil {
			return value, inputError("%q is not an integer", text)
		}
		value = model.TypedValue{Type: kind, Integer: &n}
	case "boolean":
		text = strings.TrimSpace(text)
		if text != "true" && text != "false" {
			return value, inputError("%q is not true or false", text)
		}
		b := text == "true"
		value = model.TypedValue{Type: kind, Boolean: &b}
	case "string":
		value = stringInput(text)
	default:
		return value, inputError("unsupported field type %s", kind)
	}
	if issues := model.ValidateTypedValue(value); len(issues) != 0 {
		return value, inputError("%s", issues[0].Message)
	}
	return value, nil
}

// ParseDelimited imports one bounded UTF-8 CSV-like dataset without inferring
// types, silently dropping malformed rows, or consulting a mutable catalog.
func ParseDelimited(name string, content []byte, spec DelimitedImportSpec) (Dataset, error) {
	if err := validateDatasetPath(name, false); err != nil {
		return Dataset{}, err
	}
	if len(content) > MaxDatasetBytes {
		return Dataset{}, limitError("%s exceeds %d bytes", name, MaxDatasetBytes)
	}
	if !utf8.Valid(content) {
		return Dataset{}, inputError("%s is not valid UTF-8", name)
	}
	record, delimiter, err := validateImportSpec(spec)
	if err != nil {
		return Dataset{}, err
	}
	fieldTypes := map[string]string{}
	for _, field := range record.Fields {
		fieldTypes[field.Name] = field.Type
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(content, []byte{0xef, 0xbb, 0xbf})))
	reader.Comma, reader.FieldsPerRecord = delimiter, len(spec.Columns)
	reader.ReuseRecord = true
	items := []model.TypedValue{}
	headerRead := !spec.HasHeader
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Dataset{}, inputError("%s row %d: %s", name, len(items)+1, err)
		}
		if !headerRead {
			for i, column := range spec.Columns {
				if strings.TrimSpace(row[i]) != column {
					return Dataset{}, inputError("%s header column %d must be %s", name, i+1, column)
				}
			}
			headerRead = true
			continue
		}
		if len(items) >= model.MaxCollectionItems {
			return Dataset{}, limitError("%s exceeds %d records", name, model.MaxCollectionItems)
		}
		fields := map[string]model.TypedValue{}
		for i, column := range spec.Columns {
			value, err := parseInputScalar(row[i], fieldTypes[column])
			if err != nil {
				return Dataset{}, inputError("%s row %d field %s: %s", name, len(items)+1, column, err)
			}
			fields[column] = value
		}
		for _, generated := range spec.GeneratedFields {
			if generated.Start > model.MaxBehaviorInteger-int64(len(items)) {
				return Dataset{}, inputError("%s generated field %s overflows the safe integer range", name, generated.Field)
			}
			n := generated.Start + int64(len(items))
			if generated.Kind == "row-number" {
				fields[generated.Field] = model.TypedValue{Type: "integer", Integer: &n}
			} else {
				value, err := parseInputScalar(generated.Prefix+strconv.FormatInt(n, 10), "string")
				if err != nil {
					return Dataset{}, err
				}
				fields[generated.Field] = value
			}
		}
		for field, value := range spec.Defaults {
			fields[field] = cloneInput(value)
		}
		ref := spec.RecordRef
		items = append(items, model.TypedValue{Type: "record", RecordRef: &ref, Record: fields})
	}
	if len(items) == 0 {
		return Dataset{}, inputError("%s contains no data rows", name)
	}
	ref := spec.RecordRef
	values := model.TypedValue{Type: "collection", RecordRef: &ref, Collection: &items}
	encoded, _ := json.Marshal(values)
	if len(encoded) > model.MaxStructuredValueBytes {
		return Dataset{}, limitError("%s exceeds %d typed collection bytes", name, model.MaxStructuredValueBytes)
	}
	if issues := model.ValidateStructuredTypedValue(values, spec.DataContracts); len(issues) != 0 {
		return Dataset{}, inputError("%s: %s", name, issues[0].Message)
	}
	return Dataset{Name: name, Digest: contentDigest(values), SourceDigest: rawDigest(content), Values: values, RowCount: len(items)}, nil
}

// ImportDataset accepts one delimited file or a ZIP containing delimited files.
// Archive paths become deterministic case names; nothing is extracted to disk.
// One malformed entry rejects the entire import rather than producing a partial suite.
func ImportDataset(name string, content []byte, spec DelimitedImportSpec) ([]Dataset, error) {
	if err := validateDatasetPath(name, false); err != nil {
		return nil, err
	}
	if len(content) > MaxImportBytes {
		return nil, limitError("upload exceeds %d bytes", MaxImportBytes)
	}
	isZip := strings.EqualFold(path.Ext(name), ".zip") || bytes.HasPrefix(content, []byte{'P', 'K', 3, 4}) || bytes.HasPrefix(content, []byte{'P', 'K', 5, 6})
	if !isZip {
		dataset, err := ParseDelimited(name, content, spec)
		if err != nil {
			return nil, err
		}
		return []Dataset{dataset}, nil
	}
	if _, _, err := validateImportSpec(spec); err != nil {
		return nil, err
	}
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, inputError("invalid ZIP: %s", err)
	}
	if len(archive.File) > MaxArchiveEntries {
		return nil, limitError("archive exceeds %d entries", MaxArchiveEntries)
	}
	files := make([]*zip.File, 0, len(archive.File))
	seen := map[string]bool{}
	var total uint64
	for _, entry := range archive.File {
		isDir := entry.FileInfo().IsDir()
		if err := validateDatasetPath(entry.Name, isDir); err != nil {
			return nil, err
		}
		key := strings.TrimSuffix(entry.Name, "/")
		if seen[key] {
			return nil, inputError("duplicate archive path %s", key)
		}
		seen[key] = true
		if !isDir && !entry.Mode().IsRegular() {
			return nil, inputError("archive entry %s is not a regular file", entry.Name)
		}
		if isDir {
			continue
		}
		if entry.UncompressedSize64 > MaxDatasetBytes {
			return nil, limitError("archive entry %s exceeds %d bytes", entry.Name, MaxDatasetBytes)
		}
		if entry.CompressedSize64 > MaxImportBytes || entry.UncompressedSize64 > entry.CompressedSize64*MaxCompressionRatio+compressionAllowance {
			return nil, limitError("archive entry %s exceeds compression ratio limit", entry.Name)
		}
		total += entry.UncompressedSize64
		if total > MaxExpandedBytes {
			return nil, limitError("archive exceeds %d expanded bytes", MaxExpandedBytes)
		}
		files = append(files, entry)
		if len(files) > MaxDatasets {
			return nil, limitError("archive exceeds %d datasets", MaxDatasets)
		}
	}
	if len(files) == 0 {
		return nil, inputError("ZIP contains no datasets")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	datasets := make([]Dataset, 0, len(files))
	for _, entry := range files {
		reader, err := entry.Open()
		if err != nil {
			return nil, inputError("archive entry %s: %s", entry.Name, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(reader, MaxDatasetBytes+1))
		closeErr := reader.Close()
		if readErr != nil || closeErr != nil {
			return nil, inputError("archive entry %s failed integrity check", entry.Name)
		}
		if len(data) > MaxDatasetBytes {
			return nil, limitError("archive entry %s exceeds byte limit", entry.Name)
		}
		if uint64(len(data)) != entry.UncompressedSize64 {
			return nil, inputError("archive entry %s has an inconsistent expanded size", entry.Name)
		}
		dataset, err := ParseDelimited(entry.Name, data, spec)
		if err != nil {
			return nil, err
		}
		datasets = append(datasets, dataset)
	}
	return datasets, nil
}

// ExpandBatch constructs a deterministic Cartesian matrix. Earlier axes vary
// more slowly. Axes may replace explicit base parameters; the dataset port is
// reserved. Every case owns deep copies of its inputs and exact pin context.
func ExpandBatch(datasets []Dataset, input string, base map[string]model.TypedValue, axes []MatrixAxis, context BatchContext) ([]BatchCase, error) {
	if len(datasets) < 1 || len(datasets) > MaxDatasets {
		return nil, limitError("batch requires 1..%d datasets", MaxDatasets)
	}
	if !inputName.MatchString(input) || !digestName.MatchString(context.DefinitionDigest) {
		return nil, inputError("valid dataset input name and exact definition digest are required")
	}
	if err := validateInputContracts(context.DataContracts); err != nil {
		return nil, err
	}
	if len(context.Pins) > 64 {
		return nil, limitError("at most 64 additional pins are supported")
	}
	for name, digest := range context.Pins {
		if len(name) == 0 || len(name) > 256 || !utf8.ValidString(name) || !digestName.MatchString(digest) {
			return nil, inputError("pin %q requires a name and exact digest", name)
		}
		for _, r := range name {
			if unicode.IsControl(r) {
				return nil, inputError("pin names cannot contain control characters")
			}
		}
	}
	// Contracts resolve nominal types during validation, but the immutable
	// definition stores their bodies once. Cases retain only exact data pins.
	recordedContext := BatchContext{DefinitionDigest: context.DefinitionDigest, Pins: cloneInput(context.Pins)}
	if recordedContext.Pins == nil {
		recordedContext.Pins = map[string]string{}
	}
	for _, lock := range context.DataContracts {
		name := "data:" + lock.Contract.ID + "@" + lock.Contract.Version
		if digest, exists := recordedContext.Pins[name]; exists && digest != lock.Digest {
			return nil, inputError("pin %s conflicts with its exact data contract", name)
		}
		recordedContext.Pins[name] = lock.Digest
	}
	if len(recordedContext.Pins) > 96 {
		return nil, limitError("at most 96 combined exact pins are supported")
	}
	if len(axes) > 15 || len(base) > 16 {
		return nil, limitError("at most 16 input parameters are supported")
	}
	for name := range base {
		if !inputName.MatchString(name) {
			return nil, inputError("invalid base input name %q", name)
		}
	}
	if issues := model.ValidateStructuredValueMap(base, context.DataContracts); len(issues) != 0 {
		return nil, inputError("base inputs: %s", issues[0].Message)
	}
	parameterNames := map[string]bool{input: true}
	for name := range base {
		parameterNames[name] = true
	}
	count := len(datasets)
	axisNames := map[string]bool{}
	for _, axis := range axes {
		parts, validPath := axisPath(axis.Name)
		if !validPath || parts[0] == input || axisNames[axis.Name] || len(axis.Values) == 0 {
			return nil, inputError("each matrix axis needs a unique non-dataset name and nonempty values")
		}
		for name := range axisNames {
			if strings.HasPrefix(name, axis.Name+".") || strings.HasPrefix(axis.Name, name+".") {
				return nil, inputError("matrix axes cannot overlap a record and one of its fields")
			}
		}
		original, originalExists := axisOriginal(base, axis.Name)
		if len(parts) == 2 && !originalExists {
			return nil, inputError("axis %s must name an existing field in a base record input", axis.Name)
		}
		axisNames[axis.Name], parameterNames[parts[0]] = true, true
		if len(axis.Values) > MaxBatchCases/count {
			return nil, limitError("matrix exceeds %d cases", MaxBatchCases)
		}
		count *= len(axis.Values)
		seenValues := map[string]bool{}
		for index, value := range axis.Values {
			if issues := model.ValidateStructuredTypedValue(value, context.DataContracts); len(issues) != 0 {
				return nil, inputError("axis %s: %s", axis.Name, issues[0].Message)
			}
			if index > 0 && !model.SameBehaviorType(model.ValueBehaviorType(value), model.ValueBehaviorType(axis.Values[0])) {
				return nil, inputError("axis %s values must have one exact nominal type", axis.Name)
			}
			if originalExists && !model.SameBehaviorType(model.ValueBehaviorType(value), model.ValueBehaviorType(original)) {
				return nil, inputError("axis %s must retain its base parameter's exact nominal type", axis.Name)
			}
			digest := contentDigest(value)
			if seenValues[digest] {
				return nil, inputError("axis %s repeats a value", axis.Name)
			}
			seenValues[digest] = true
		}
	}
	if len(parameterNames) > 16 {
		return nil, limitError("matrix produces more than 16 input parameters")
	}
	seenDatasets := map[string]bool{}
	contextBytes, _ := json.Marshal(recordedContext)
	minimumBatchBytes := 0
	for _, dataset := range datasets {
		if err := validateDatasetPath(dataset.Name, false); err != nil {
			return nil, err
		}
		if seenDatasets[dataset.Name] {
			return nil, inputError("duplicate dataset name %s", dataset.Name)
		}
		seenDatasets[dataset.Name] = true
		if dataset.Values.Type != "collection" || dataset.Values.Collection == nil || len(*dataset.Values.Collection) == 0 || dataset.RowCount != len(*dataset.Values.Collection) || dataset.Digest != contentDigest(dataset.Values) || !digestName.MatchString(dataset.SourceDigest) {
			return nil, inputError("dataset %s has inconsistent contents or provenance", dataset.Name)
		}
		if issues := model.ValidateStructuredTypedValue(dataset.Values, context.DataContracts); len(issues) != 0 {
			return nil, inputError("dataset %s: %s", dataset.Name, issues[0].Message)
		}
		// This lower bound rejects a large Cartesian expansion before cloning
		// any cases. The exact byte accounting below also includes parameter
		// names, base/axis values and per-case provenance.
		valueBytes, _ := json.Marshal(dataset.Values)
		minimumBatchBytes += (count / len(datasets)) * (len(contextBytes) + len(valueBytes))
		if minimumBatchBytes > MaxBatchBytes {
			return nil, limitError("matrix exceeds %d expanded case bytes", MaxBatchBytes)
		}
	}
	cases := make([]BatchCase, 0, count)
	batchBytes := 0
	for _, dataset := range datasets {
		inputs := cloneInput(base)
		if inputs == nil {
			inputs = map[string]model.TypedValue{}
		}
		inputs[input] = dataset.Values
		var expand func(int) error
		expand = func(index int) error {
			if index < len(axes) {
				axis := axes[index]
				for _, value := range axis.Values {
					setAxisInput(inputs, axis.Name, value)
					if err := expand(index + 1); err != nil {
						return err
					}
				}
				return nil
			}
			if issues := model.ValidateStructuredValueMap(inputs, context.DataContracts); len(issues) != 0 {
				return inputError("case inputs: %s", issues[0].Message)
			}
			inputDigest := contentDigest(inputs)
			identity := struct {
				Dataset       string       `json:"dataset"`
				DatasetDigest string       `json:"datasetDigest"`
				SourceDigest  string       `json:"sourceDigest"`
				InputDigest   string       `json:"inputDigest"`
				Context       BatchContext `json:"context"`
			}{dataset.Name, dataset.Digest, dataset.SourceDigest, inputDigest, recordedContext}
			item := BatchCase{ID: contentDigest(identity), Dataset: dataset.Name, DatasetDigest: dataset.Digest, SourceDigest: dataset.SourceDigest, InputDigest: inputDigest, Inputs: inputs, Context: recordedContext}
			encoded, _ := json.Marshal(item)
			batchBytes += len(encoded)
			if batchBytes > MaxBatchBytes {
				return limitError("matrix exceeds %d expanded case bytes", MaxBatchBytes)
			}
			cases = append(cases, cloneInput(item))
			return nil
		}
		if err := expand(0); err != nil {
			return nil, err
		}
	}
	return cases, nil
}
