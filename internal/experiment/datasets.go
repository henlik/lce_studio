package experiment

import (
	"context"
	_ "embed"
	"encoding/json"
	"sort"
)

// The supplied archive contains only task data. Keep it portable and explicit;
// production never reads a personal Downloads directory or extracts a ZIP.
//
//go:embed fixtures/scheduling-tasksets.json
var suppliedSchedulingData []byte

func SuppliedSchedulingDatasets(ctx context.Context, spec DelimitedImportSpec) ([]Dataset, error) {
	rows := map[string]string{}
	if err := json.Unmarshal(suppliedSchedulingData, &rows); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for name := range rows {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]Dataset, 0, len(names))
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dataset, err := ParseDelimited(name, []byte(rows[name]), spec)
		if err != nil {
			return nil, err
		}
		result = append(result, dataset)
	}
	return result, nil
}
