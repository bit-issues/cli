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

// ListNoteForTest exposes the list note builder so regression tests can assert
// the final rendered result, budget note included, stays within MaxResultBytes.
func ListNoteForTest(offset, kept, total, requested int) string {
	return listNote(offset, kept, total, requested)
}
