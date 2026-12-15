package bitissues_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	clientgo "github.com/bit-issues/client-go"

	"github.com/bit-issues/cli/internal/bitissues"
)

const (
	vectorSchemaVersion = 1
	limitUpperBound     = 100
	limitLowerBound     = 1
	defaultPageSize     = 20
)

type stripVectorFile struct {
	Schema             int           `json:"schema"`
	Description        string        `json:"description"`
	StrippedCharacters []string      `json:"stripped_characters"`
	Cases              []stripVector `json:"cases"`
}

type stripVector struct {
	Name     string `json:"name"`
	Input    string `json:"input"`
	Expected string `json:"expected"`
	Accepted bool   `json:"accepted"`
}

func TestSanitizeSearchGoldenVectors(t *testing.T) {
	t.Parallel()

	vectors := loadStripVectors(t)
	if vectors.Schema != vectorSchemaVersion {
		t.Fatalf("unexpected fixture schema: got %d, want %d", vectors.Schema, vectorSchemaVersion)
	}
	if len(vectors.StrippedCharacters) == 0 {
		t.Fatal("fixture has no stripped characters")
	}

	for _, vector := range vectors.Cases {
		t.Run(vector.Name, func(t *testing.T) {
			t.Parallel()

			got := bitissues.SanitizeSearchForTest(vector.Input)
			if got != vector.Expected {
				t.Errorf("SanitizeSearch(%q) = %q, want %q", vector.Input, got, vector.Expected)
			}
			if accepted := got != ""; accepted != vector.Accepted {
				t.Errorf("SanitizeSearch(%q) accepted = %t, want %t", vector.Input, accepted, vector.Accepted)
			}
		})
	}
}

func TestFilterValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statuses   []string
		priorities []string
	}{
		{
			name:       "valid multi-value",
			statuses:   []string{"New", "In Progress", "On Hold"},
			priorities: []string{"Trivial", "Blocker"},
		},
		{
			name:       "empty slices",
			statuses:   nil,
			priorities: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := bitissues.ValidateStatusesForTest(tt.statuses); err != nil {
				t.Errorf("ValidateStatuses(%v) = %v, want nil", tt.statuses, err)
			}
			if err := bitissues.ValidatePrioritiesForTest(tt.priorities); err != nil {
				t.Errorf("ValidatePriorities(%v) = %v, want nil", tt.priorities, err)
			}
		})
	}
}

func TestFilterRejectsInvalidEnums(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		values   []string
		validate func([]string) error
	}{
		{name: "lowercase status", values: []string{"in progress"}, validate: bitissues.ValidateStatusesForTest},
		{name: "unknown status", values: []string{"New", "Nope"}, validate: bitissues.ValidateStatusesForTest},
		{name: "lowercase priority", values: []string{"minor"}, validate: bitissues.ValidatePrioritiesForTest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := tt.validate(tt.values); err == nil {
				t.Errorf("values %v accepted by %s", tt.values, tt.name)
			}
		})
	}
}

func TestFilterErrorsUseClientGoValues(t *testing.T) {
	t.Parallel()

	t.Run("status", func(t *testing.T) {
		t.Parallel()

		assertAllowedValues(t, bitissues.ValidateStatusesForTest([]string{"Nope"}), clientgo.AllStatuses())
	})

	t.Run("priority", func(t *testing.T) {
		t.Parallel()

		assertAllowedValues(t, bitissues.ValidatePrioritiesForTest([]string{"Nope"}), clientgo.AllPriorities())
	})
}

func TestClampLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero", input: 0, want: defaultPageSize},
		{name: "within", input: defaultPageSize, want: defaultPageSize},
		{name: "above", input: limitUpperBound + 1, want: limitUpperBound},
		{name: "below", input: -1, want: limitLowerBound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := bitissues.ClampLimitForTest(tt.input); got != tt.want {
				t.Errorf("ClampLimit(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalizeSort(t *testing.T) {
	t.Parallel()

	defaultSort := string(clientgo.DefaultSort)
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "default", input: "", want: defaultSort},
		{name: "ascending", input: string(clientgo.SortCreatedAtAsc), want: string(clientgo.SortCreatedAtAsc)},
		{
			name:  "descending priority",
			input: string(clientgo.SortPriorityDesc),
			want:  string(clientgo.SortPriorityDesc),
		},
		{name: "invalid", input: "bogus", want: defaultSort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := bitissues.NormalizeSortForTest(tt.input); got != tt.want {
				t.Errorf("NormalizeSort(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func assertAllowedValues[T ~string](t *testing.T, err error, want []T) {
	t.Helper()

	if err == nil {
		t.Fatal("validation accepted an invalid enum value")
	}

	_, rendered, ok := strings.Cut(err.Error(), "allowed values: ")
	if !ok {
		t.Fatalf("error lacks allowed values: %v", err)
	}

	got := strings.Split(rendered, ", ")
	if len(got) != len(want) {
		t.Fatalf("allowed values = %v, want %v", got, want)
	}
	for i, value := range want {
		if got[i] != string(value) {
			t.Errorf("allowed value %d = %q, want %q", i, got[i], value)
		}
	}
}

func loadStripVectors(t *testing.T) stripVectorFile {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}

	path := filepath.Join(filepath.Dir(file), "..", "..", "testdata", "search_strip_vectors.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden vectors: %v", err)
	}

	var vectors stripVectorFile
	if parseErr := json.Unmarshal(data, &vectors); parseErr != nil {
		t.Fatalf("parse golden vectors: %v", parseErr)
	}

	return vectors
}
