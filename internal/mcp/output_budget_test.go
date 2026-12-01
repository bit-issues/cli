package mcp_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/bit-issues/cli/internal/mcp"
)

const (
	cjkRuneCount    = 3000
	cjkCommentCount = 100
)

func TestPageNoteUsesRetainedCount(t *testing.T) {
	t.Parallel()

	if got := mcp.PageNoteForTest(0, 8, 200); got != "Showing 8 of 200; use offset to page" {
		t.Fatalf("pageNote(0, 8, 200) = %q, want the retained count", got)
	}
	if got := mcp.PageNoteForTest(100, 100, 200); got != "" {
		t.Fatalf("pageNote(100, 100, 200) = %q, want empty for the last page", got)
	}
}

// TestHundredCJKCommentsFitBudget reproduces the N2 worst case: a full page of
// 100 comments whose content is multi-byte CJK. The untrimmed result far
// exceeds the budget, and the trimmed result must fit MaxResultBytes.
func TestHundredCJKCommentsFitBudget(t *testing.T) {
	t.Parallel()

	comments := make([]mcp.Comment, cjkCommentCount)
	for i := range comments {
		comments[i] = mcp.Comment{ID: int64(i + 1), Content: strings.Repeat("漢", cjkRuneCount)}
	}

	full, err := json.Marshal(mcp.ListCommentsOut{Comments: comments, Total: cjkCommentCount, Limit: cjkCommentCount})
	if err != nil {
		t.Fatalf("marshal full page: %v", err)
	}
	if len(full) <= mcp.MaxResultBytes {
		t.Fatalf("fixture too small: full page = %d bytes, want > %d", len(full), mcp.MaxResultBytes)
	}

	kept, dropped := mcp.FitBudgetForTest(comments, func(sub []mcp.Comment) ([]byte, error) {
		return json.Marshal(mcp.ListCommentsOut{Comments: sub, Total: cjkCommentCount, Limit: cjkCommentCount})
	})
	if !dropped {
		t.Fatal("expected trailing comments dropped to fit the budget")
	}
	if len(kept) == 0 || len(kept) >= cjkCommentCount {
		t.Fatalf("kept = %d, want a non-empty proper prefix of %d", len(kept), cjkCommentCount)
	}

	data, err := json.Marshal(mcp.ListCommentsOut{Comments: kept, Total: cjkCommentCount, Limit: cjkCommentCount})
	if err != nil {
		t.Fatalf("marshal kept page: %v", err)
	}
	if len(data) > mcp.MaxResultBytes {
		t.Errorf("trimmed page = %d bytes, want <= %d", len(data), mcp.MaxResultBytes)
	}
}

// TestBudgetMeasuredOnRenderedEncoding covers the case where the compact
// payload fits MaxResultBytes but the indented text that textResult emits does
// not. The budget must measure the rendered encoding.
func TestBudgetMeasuredOnRenderedEncoding(t *testing.T) {
	t.Parallel()

	var matching []mcp.Comment
	for size := 1; size <= 4000; size++ {
		comments := make([]mcp.Comment, 100)
		for i := range comments {
			comments[i] = mcp.Comment{ID: int64(i + 1), Content: strings.Repeat("a", size)}
		}
		out := mcp.ListCommentsOut{Comments: comments, Total: len(comments), Limit: len(comments)}
		compact, err := json.Marshal(out)
		if err != nil {
			t.Fatalf("marshal compact: %v", err)
		}
		rendered, err := mcp.MarshalIndentedForTest(out)
		if err != nil {
			t.Fatalf("marshal rendered: %v", err)
		}
		if len(compact) < mcp.MaxResultBytes && len(rendered) > mcp.MaxResultBytes {
			matching = comments
			break
		}
	}
	if matching == nil {
		t.Fatal("could not construct a compact-under/rendered-over page")
	}

	kept, dropped := mcp.FitBudgetForTest(matching, func(sub []mcp.Comment) ([]byte, error) {
		return mcp.MarshalIndentedForTest(mcp.ListCommentsOut{
			Comments: sub,
			Total:    len(matching),
			Limit:    len(matching),
		})
	})
	if !dropped {
		t.Fatal("fitBudget accepted a page whose rendered encoding exceeds the budget")
	}
	if len(kept) >= len(matching) {
		t.Fatalf("kept = %d, want fewer than %d", len(kept), len(matching))
	}
}

func TestSmallPageFitsWithoutDropping(t *testing.T) {
	t.Parallel()

	comments := []mcp.Comment{{ID: 1, Content: "short"}, {ID: 2, Content: "also short"}}

	kept, dropped := mcp.FitBudgetForTest(comments, func(sub []mcp.Comment) ([]byte, error) {
		return json.Marshal(sub)
	})
	if dropped {
		t.Error("small page reported as dropped")
	}
	if len(kept) != len(comments) {
		t.Errorf("kept = %d, want %d", len(kept), len(comments))
	}
}

func TestEmptyPageFitsWithoutDropping(t *testing.T) {
	t.Parallel()

	kept, dropped := mcp.FitBudgetForTest([]mcp.Comment{}, func(sub []mcp.Comment) ([]byte, error) {
		return json.Marshal(sub)
	})
	if dropped || len(kept) != 0 {
		t.Errorf("kept = %d, dropped = %t, want empty and not dropped", len(kept), dropped)
	}
}

func TestBudgetFallsBackToEmptyOnMarshalError(t *testing.T) {
	t.Parallel()

	kept, dropped := mcp.FitBudgetForTest([]mcp.Comment{{ID: 1}}, func([]mcp.Comment) ([]byte, error) {
		return nil, errors.New("marshal failed")
	})
	if !dropped {
		t.Error("marshal failure not reported as dropped")
	}
	if len(kept) != 0 {
		t.Errorf("kept = %d, want empty", len(kept))
	}
}
