// Package render formats MCP tool results and enforces the output byte budget.
package render

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// TruncateLength bounds the rune length of projected free-text fields.
	TruncateLength  = 2000
	truncatedMarker = " [truncated]"
	indentText      = "  "
	// MaxResultBytes bounds the rendered tool result so a page of long
	// content stays within the MCP client output budget (Claude Code's
	// 25,000-token default and the hosted ~150,000-char limit). FitBudget
	// measures the same indented JSON that TextResult returns; the
	// structuredContent is compact and therefore smaller, so both stay under
	// the budget even for multi-byte CJK content.
	MaxResultBytes = 48 * 1024
)

// TextResult renders out as an indented JSON text block. An encoding failure
// yields a stable, non-leaking message.
func TextResult(out any) *mcpsdk.CallToolResult {
	data, err := MarshalIndented(out)

	var text mcpsdk.TextContent
	if err != nil {
		text.Text = "result encoding failed"

		return callResult(text)
	}
	text.Text = string(data)

	return callResult(text)
}

// MarshalIndented encodes v as indented JSON, the same encoding TextResult emits.
func MarshalIndented(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", indentText)
	if err != nil {
		return nil, fmt.Errorf("marshal indented result: %w", err)
	}

	return data, nil
}

func callResult(text mcpsdk.TextContent) *mcpsdk.CallToolResult {
	var result mcpsdk.CallToolResult
	result.Content = []mcpsdk.Content{&text}

	return &result
}

// TruncateText bounds a free-text field to TruncateLength runes, appending a
// marker when it was shortened.
func TruncateText(value string) string {
	runes := []rune(value)
	if len(runes) <= TruncateLength {
		return value
	}

	return string(runes[:TruncateLength]) + truncatedMarker
}

// PageNote reports the pagination note for a page that did not reach the end.
func PageNote(offset, shown, total int) string {
	if offset+shown >= total {
		return ""
	}

	return "Showing " + strconv.Itoa(offset+shown) + " of " + strconv.Itoa(total) + "; use offset to page"
}

// ListNote renders the pagination note for a kept prefix of a fetched page. When
// items were dropped to fit the budget it also carries the budget note. The list
// handlers call it both inside FitBudget's measuring callback and for the final
// result, so the measured bytes match the rendered note.
func ListNote(offset, kept, total, requested int) string {
	note := PageNote(offset, kept, total)
	if kept < requested {
		return joinNote(note, budgetNote(kept))
	}

	return note
}

// FitBudget returns the longest prefix of items whose marshaled form (produced
// by marshal) fits MaxResultBytes, and reports whether any item was dropped.
func FitBudget[T any](items []T, marshal func([]T) ([]byte, error)) ([]T, bool) {
	kept := len(items)
	for kept > 0 {
		data, err := marshal(items[:kept])
		if err == nil && len(data) <= MaxResultBytes {
			break
		}

		kept--
	}

	return items[:kept], kept < len(items)
}

// budgetNote tells the model a page was trimmed to fit the result budget so it
// narrows the query instead of reading a silently short page.
func budgetNote(kept int) string {
	return "output truncated to " + strconv.Itoa(kept) +
		" items to fit the result budget; narrow the query or use offset"
}

// joinNote joins the non-empty note fragments of a list result into one note.
func joinNote(notes ...string) string {
	parts := make([]string, 0, len(notes))
	for _, note := range notes {
		if note != "" {
			parts = append(parts, note)
		}
	}

	return strings.Join(parts, "; ")
}
