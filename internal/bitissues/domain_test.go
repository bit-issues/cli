package bitissues_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bit-issues/cli/internal/bitissues"
	clientgo "github.com/bit-issues/client-go"
)

const (
	defaultLimitBound = 20
	maxLimitBound     = 100
	minLimitBound     = 1
)

func TestTaskQueryValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		query     bitissues.TaskQuery
		wantIs    error
		wantNotIs []error
		wantMsg   string
	}{
		{
			name:  "zero query is valid",
			query: bitissues.TaskQuery{},
		},
		{
			name: "valid statuses and priorities pass",
			query: bitissues.TaskQuery{
				Statuses:   []string{"New", "In Progress", "On Hold"},
				Priorities: []string{"Trivial", "Blocker"},
			},
		},
		{
			name:  "search that survives sanitization passes",
			query: bitissues.TaskQuery{Search: " ++login++ "},
		},
		{
			name:   "invalid status",
			query:  bitissues.TaskQuery{Statuses: []string{"New", "bogus"}},
			wantIs: bitissues.ErrInvalidStatus,
		},
		{
			name:   "invalid priority",
			query:  bitissues.TaskQuery{Priorities: []string{"minor"}},
			wantIs: bitissues.ErrInvalidPriority,
		},
		{
			name:    "search stripping to empty",
			query:   bitissues.TaskQuery{Search: "++"},
			wantIs:  bitissues.ErrEmptySearch,
			wantMsg: `search normalizes to empty: "++"; use a different search term`,
		},
		{
			name:    "whitespace-only search strips to empty",
			query:   bitissues.TaskQuery{Search: "   "},
			wantIs:  bitissues.ErrEmptySearch,
			wantMsg: `search normalizes to empty: "   "; use a different search term`,
		},
		{
			name: "status wins over priority and search",
			query: bitissues.TaskQuery{
				Statuses:   []string{"bogus"},
				Priorities: []string{"bogus"},
				Search:     "++",
			},
			wantIs:    bitissues.ErrInvalidStatus,
			wantNotIs: []error{bitissues.ErrInvalidPriority, bitissues.ErrEmptySearch},
		},
		{
			name: "priority wins over search",
			query: bitissues.TaskQuery{
				Priorities: []string{"bogus"},
				Search:     "++",
			},
			wantIs:    bitissues.ErrInvalidPriority,
			wantNotIs: []error{bitissues.ErrEmptySearch},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.query.Validate()
			if tt.wantIs == nil {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}

				return
			}

			if !errors.Is(err, tt.wantIs) {
				t.Errorf("Validate() error = %v, want %v", err, tt.wantIs)
			}
			for _, sentinel := range tt.wantNotIs {
				if errors.Is(err, sentinel) {
					t.Errorf("Validate() error = %v, want it not to wrap %v", err, sentinel)
				}
			}
			if tt.wantMsg != "" {
				if err == nil || err.Error() != tt.wantMsg {
					t.Errorf("Validate() error = %v, want exact message %q", err, tt.wantMsg)
				}
			}
		})
	}
}

func TestTaskQueryNormalize(t *testing.T) {
	t.Parallel()

	defaultSort := string(clientgo.DefaultSort)
	tests := []struct {
		name       string
		query      bitissues.TaskQuery
		wantSearch string
		wantSort   string
		wantLimit  int
		wantOffset int
	}{
		{
			name:      "zero values take REST defaults",
			query:     bitissues.TaskQuery{},
			wantSort:  defaultSort,
			wantLimit: defaultLimitBound,
		},
		{
			name:       "search is sanitized",
			query:      bitissues.TaskQuery{Search: " ++login++ "},
			wantSearch: "login",
			wantSort:   defaultSort,
			wantLimit:  defaultLimitBound,
		},
		{
			name:      "invalid sort defaults to newest first",
			query:     bitissues.TaskQuery{Sort: "bogus"},
			wantSort:  defaultSort,
			wantLimit: defaultLimitBound,
		},
		{
			name:      "valid sort passes through",
			query:     bitissues.TaskQuery{Sort: "created_at"},
			wantSort:  "created_at",
			wantLimit: defaultLimitBound,
		},
		{
			name:      "limit above max clamps down",
			query:     bitissues.TaskQuery{Limit: maxLimitBound + 1},
			wantSort:  defaultSort,
			wantLimit: maxLimitBound,
		},
		{
			name:      "limit at max passes through",
			query:     bitissues.TaskQuery{Limit: maxLimitBound},
			wantSort:  defaultSort,
			wantLimit: maxLimitBound,
		},
		{
			name:      "negative limit floors to min",
			query:     bitissues.TaskQuery{Limit: -5},
			wantSort:  defaultSort,
			wantLimit: minLimitBound,
		},
		{
			name:       "negative offset clamps to zero",
			query:      bitissues.TaskQuery{Offset: -5},
			wantSort:   defaultSort,
			wantLimit:  defaultLimitBound,
			wantOffset: 0,
		},
		{
			name:       "offset above max clamps down",
			query:      bitissues.TaskQuery{Offset: bitissues.MaxOffsetForTest + 1},
			wantSort:   defaultSort,
			wantLimit:  defaultLimitBound,
			wantOffset: bitissues.MaxOffsetForTest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			before := tt.query
			got := tt.query.Normalize()

			if got.Search != tt.wantSearch {
				t.Errorf("Search = %q, want %q", got.Search, tt.wantSearch)
			}
			if got.Sort != tt.wantSort {
				t.Errorf("Sort = %q, want %q", got.Sort, tt.wantSort)
			}
			if got.Limit != tt.wantLimit {
				t.Errorf("Limit = %d, want %d", got.Limit, tt.wantLimit)
			}
			if got.Offset != tt.wantOffset {
				t.Errorf("Offset = %d, want %d", got.Offset, tt.wantOffset)
			}
			if !reflect.DeepEqual(tt.query, before) {
				t.Errorf("Normalize mutated its receiver: %+v, want %+v", tt.query, before)
			}

			// Idempotent: a second pass changes nothing.
			again := got.Normalize()
			if again.Search != got.Search || again.Sort != got.Sort ||
				again.Limit != got.Limit || again.Offset != got.Offset {
				t.Errorf("Normalize not idempotent: %+v then %+v", got, again)
			}
		})
	}
}
