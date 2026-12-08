package mcp_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bit-issues/cli/internal/mcp"
	mcpcomments "github.com/bit-issues/cli/internal/mcp/comments"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	clientgo "github.com/bit-issues/client-go"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	cjkRuneCount    = 3000
	cjkCommentCount = 100
)

func TestPageNoteUsesRetainedCount(t *testing.T) {
	t.Parallel()

	if got := render.PageNote(0, 8, 200); got != "Showing 8 of 200; use offset to page" {
		t.Fatalf("pageNote(0, 8, 200) = %q, want the retained count", got)
	}
	if got := render.PageNote(100, 100, 200); got != "" {
		t.Fatalf("pageNote(100, 100, 200) = %q, want empty for the last page", got)
	}
}

// TestHundredCJKCommentsFitBudget reproduces the N2 worst case: a full page of
// 100 comments whose content is multi-byte CJK. The untrimmed result far
// exceeds the budget, and the trimmed result must fit MaxResultBytes.
func TestHundredCJKCommentsFitBudget(t *testing.T) {
	t.Parallel()

	comments := make([]dto.Comment, cjkCommentCount)
	for i := range comments {
		comments[i] = dto.Comment{ID: int64(i + 1), Content: strings.Repeat("漢", cjkRuneCount)}
	}

	full, err := json.Marshal(
		mcpcomments.ListTaskCommentsOutput{Comments: comments, Total: cjkCommentCount, Limit: cjkCommentCount},
	)
	if err != nil {
		t.Fatalf("marshal full page: %v", err)
	}
	if len(full) <= render.MaxResultBytes {
		t.Fatalf("fixture too small: full page = %d bytes, want > %d", len(full), render.MaxResultBytes)
	}

	kept, dropped := render.FitBudget(comments, func(sub []dto.Comment) ([]byte, error) {
		return json.Marshal(
			mcpcomments.ListTaskCommentsOutput{Comments: sub, Total: cjkCommentCount, Limit: cjkCommentCount},
		)
	})
	if !dropped {
		t.Fatal("expected trailing comments dropped to fit the budget")
	}
	if len(kept) == 0 || len(kept) >= cjkCommentCount {
		t.Fatalf("kept = %d, want a non-empty proper prefix of %d", len(kept), cjkCommentCount)
	}

	data, err := json.Marshal(
		mcpcomments.ListTaskCommentsOutput{Comments: kept, Total: cjkCommentCount, Limit: cjkCommentCount},
	)
	if err != nil {
		t.Fatalf("marshal kept page: %v", err)
	}
	if len(data) > render.MaxResultBytes {
		t.Errorf("trimmed page = %d bytes, want <= %d", len(data), render.MaxResultBytes)
	}
}

// TestBudgetMeasuredOnRenderedEncoding covers the case where the compact
// payload fits MaxResultBytes but the indented text that textResult emits does
// not. The budget must measure the rendered encoding.
func TestBudgetMeasuredOnRenderedEncoding(t *testing.T) {
	t.Parallel()

	var matching []dto.Comment
	for size := 1; size <= 4000; size++ {
		comments := make([]dto.Comment, 100)
		for i := range comments {
			comments[i] = dto.Comment{ID: int64(i + 1), Content: strings.Repeat("a", size)}
		}
		out := mcpcomments.ListTaskCommentsOutput{Comments: comments, Total: len(comments), Limit: len(comments)}
		compact, err := json.Marshal(out)
		if err != nil {
			t.Fatalf("marshal compact: %v", err)
		}
		rendered, err := render.MarshalIndented(out)
		if err != nil {
			t.Fatalf("marshal rendered: %v", err)
		}
		if len(compact) < render.MaxResultBytes && len(rendered) > render.MaxResultBytes {
			matching = comments
			break
		}
	}
	if matching == nil {
		t.Fatal("could not construct a compact-under/rendered-over page")
	}

	kept, dropped := render.FitBudget(matching, func(sub []dto.Comment) ([]byte, error) {
		return render.MarshalIndented(mcpcomments.ListTaskCommentsOutput{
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

	comments := []dto.Comment{{ID: 1, Content: "short"}, {ID: 2, Content: "also short"}}

	kept, dropped := render.FitBudget(comments, func(sub []dto.Comment) ([]byte, error) {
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

	kept, dropped := render.FitBudget([]dto.Comment{}, func(sub []dto.Comment) ([]byte, error) {
		return json.Marshal(sub)
	})
	if dropped || len(kept) != 0 {
		t.Errorf("kept = %d, dropped = %t, want empty and not dropped", len(kept), dropped)
	}
}

func TestBudgetFallsBackToEmptyOnMarshalError(t *testing.T) {
	t.Parallel()

	kept, dropped := render.FitBudget([]dto.Comment{{ID: 1}}, func([]dto.Comment) ([]byte, error) {
		return nil, errors.New("marshal failed")
	})
	if !dropped {
		t.Error("marshal failure not reported as dropped")
	}
	if len(kept) != 0 {
		t.Errorf("kept = %d, want empty", len(kept))
	}
}

// TestFitBudgetMeasuresBudgetNote covers the case where the budget note is
// appended to a trimmed page: the note must be part of the measured bytes so the
// final rendered result stays within MaxResultBytes.
func TestFitBudgetMeasuresBudgetNote(t *testing.T) {
	t.Parallel()

	comments := make([]dto.Comment, 100)
	for i := range comments {
		comments[i] = dto.Comment{ID: int64(i + 1), Content: strings.Repeat("a", 1000)}
	}
	requested := len(comments)
	total := len(comments)

	kept, dropped := render.FitBudget(comments, func(sub []dto.Comment) ([]byte, error) {
		return render.MarshalIndented(mcpcomments.ListTaskCommentsOutput{
			Comments: sub,
			Total:    total,
			Limit:    total,
			Note:     render.ListNote(0, len(sub), total, requested),
		})
	})
	if !dropped {
		t.Fatal("expected comments dropped to fit the budget")
	}

	out := mcpcomments.ListTaskCommentsOutput{
		Comments: kept,
		Total:    total,
		Limit:    total,
		Note:     render.ListNote(0, len(kept), total, requested),
	}
	rendered, err := render.MarshalIndented(out)
	if err != nil {
		t.Fatalf("marshal final result: %v", err)
	}
	if len(rendered) > render.MaxResultBytes {
		t.Errorf("final rendered result = %d bytes, want <= %d", len(rendered), render.MaxResultBytes)
	}
	if !strings.Contains(out.Note, "output truncated") {
		t.Errorf("budget note missing from %q", out.Note)
	}
}

// TestListProjectsFinalResultFitsBudget exercises the handler end to end: an
// oversized page is trimmed and the rendered text, budget note included, stays
// within MaxResultBytes.
func TestListProjectsFinalResultFitsBudget(t *testing.T) {
	t.Parallel()

	name := strings.Repeat("x", 4000)
	item := `{"id":"p","name":"` + name +
		`","repo_url":"","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	items := make([]string, 40)
	for i := range items {
		items[i] = item
	}
	body := `{"items":[` + strings.Join(items, ",") + `],"total":1000}`

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer backend.Close()

	session, err := clientgo.NewSession(
		backend.URL+"/api/v1",
		clientgo.Tokens{},
		clientgo.WithHTTPClient(backend.Client()),
	)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}

	st, ct := mcpsdk.NewInMemoryTransports()
	server := mcp.NewServer(session, mcp.Options{Version: testVersion, StaticMode: false})
	if _, connectErr := server.Connect(t.Context(), st, nil); connectErr != nil {
		t.Fatalf("server connect: %v", connectErr)
	}

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: clientNameAlpha, Version: clientVersion}, nil)
	cs, err := client.Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}

	result, err := cs.CallTool(t.Context(), &mcpsdk.CallToolParams{
		Name:      "list_projects",
		Arguments: map[string]any{"limit": 40},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool call isError: %+v", result.Content)
	}
	text, ok := result.Content[0].(*mcpsdk.TextContent)
	if !ok {
		t.Fatalf("first content is %T, want *TextContent", result.Content[0])
	}
	if len(text.Text) > render.MaxResultBytes {
		t.Errorf("rendered result = %d bytes, want <= %d", len(text.Text), render.MaxResultBytes)
	}
	if !strings.Contains(text.Text, "output truncated") {
		t.Error("budget note missing from rendered result")
	}
}
