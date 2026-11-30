package mcp

// FitBudgetForTest exposes fitBudget for the output-budget regression test.
func FitBudgetForTest[T any](items []T, marshal func([]T) ([]byte, error)) ([]T, bool) {
	return fitBudget(items, marshal)
}
