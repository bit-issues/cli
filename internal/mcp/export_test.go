package mcp

// FitBudgetForTest exposes fitBudget for the output-budget regression test.
func FitBudgetForTest[T any](items []T, marshal func([]T) ([]byte, error)) ([]T, bool) {
	return fitBudget(items, marshal)
}

// PageNoteForTest exposes pageNote for the retained-count regression test.
func PageNoteForTest(offset, shown, total int) string {
	return pageNote(offset, shown, total)
}

// MarshalIndentedForTest exposes the encoder used by textResult for budget
// regression tests.
func MarshalIndentedForTest(v any) ([]byte, error) {
	return marshalIndented(v)
}
