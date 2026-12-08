package bitissues

import (
	"errors"
	"fmt"
	"strings"

	clientgo "github.com/bit-issues/client-go"
)

const (
	// defaultLimit is the page size used when the caller passes zero.
	defaultLimit = 20
	// maxLimit is the largest accepted page size.
	maxLimit = 100
	// minLimit is the smallest accepted page size.
	minLimit = 1
	// maxOffset bounds the accepted page offset.
	maxOffset = 100000

	stripChars = `+-<>()~*"@`
)

var (
	// ErrInvalidStatus classifies a status filter outside the allowed enum.
	ErrInvalidStatus = errors.New("invalid status")
	// ErrInvalidPriority classifies a priority filter outside the allowed enum.
	ErrInvalidPriority = errors.New("invalid priority")
	// ErrEmptySearch classifies a search that sanitizes to an empty string.
	ErrEmptySearch = errors.New("search normalizes to empty")
)

// sanitizeSearch mirrors backend/internal/tasks/domain.go sanitizeSearch and
// the shared testdata/search_strip_vectors.json fixture. Stripped operators
// are removed anywhere in the input; surrounding whitespace is trimmed.
func sanitizeSearch(search string) string {
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(stripChars, r) {
			return -1
		}

		return r
	}, search)

	return strings.TrimSpace(clean)
}

// validateStatuses checks every status against the client-go enum. The REST
// layer does not validate these values, so a bad value would silently match
// nothing; client-side validation turns that into an actionable tool error.
func validateStatuses(values []string) error {
	for _, value := range values {
		if !clientgo.Status(value).IsValid() {
			return fmt.Errorf(
				"%w: %q; allowed values: %s",
				ErrInvalidStatus,
				value,
				allowedValues(clientgo.AllStatuses()),
			)
		}
	}

	return nil
}

// validatePriorities checks every priority against the client-go enum for the
// same reason as validateStatuses.
func validatePriorities(values []string) error {
	for _, value := range values {
		if !clientgo.Priority(value).IsValid() {
			return fmt.Errorf(
				"%w: %q; allowed values: %s",
				ErrInvalidPriority,
				value,
				allowedValues(clientgo.AllPriorities()),
			)
		}
	}

	return nil
}

// joinCSV renders a validated filter slice as the comma-separated REST query
// value.
func joinCSV(values []string) string {
	return strings.Join(values, ",")
}

// allowedValues renders client-go enum values for an actionable tool error.
func allowedValues[T ~string](values []T) string {
	var rendered strings.Builder
	for i, value := range values {
		if i > 0 {
			rendered.WriteString(", ")
		}
		rendered.WriteString(string(value))
	}

	return rendered.String()
}

// clampLimit applies the REST page-size contract: zero means the default,
// negative values become the minimum and large values become the maximum.
func clampLimit(limit int) int {
	switch {
	case limit == 0:
		return defaultLimit
	case limit < minLimit:
		return minLimit
	case limit > maxLimit:
		return maxLimit
	default:
		return limit
	}
}

// normalizeSort returns a supported sort key, falling back to newest-first.
func normalizeSort(sort string) string {
	if clientgo.Sort(sort).IsValid() {
		return sort
	}

	return string(clientgo.DefaultSort)
}

func clampOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	if offset > maxOffset {
		return maxOffset
	}

	return offset
}
