package bitissues

import (
	"errors"
	"fmt"
	"strings"

	clientgo "github.com/bit-issues/client-go"
)

const (
	// DefaultLimit is the page size used when the caller passes zero.
	DefaultLimit = 20
	// MaxLimit is the largest accepted page size.
	MaxLimit = 100
	// MinLimit is the smallest accepted page size.
	MinLimit = 1
	// MaxOffset bounds the accepted page offset.
	MaxOffset = 100000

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

// SanitizeSearch mirrors backend/internal/tasks/domain.go sanitizeSearch and
// the shared testdata/search_strip_vectors.json fixture. Stripped operators
// are removed anywhere in the input; surrounding whitespace is trimmed.
func SanitizeSearch(search string) string {
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(stripChars, r) {
			return -1
		}

		return r
	}, search)

	return strings.TrimSpace(clean)
}

// ValidateStatuses checks every status against the client-go enum. The REST
// layer does not validate these values, so a bad value would silently match
// nothing; client-side validation turns that into an actionable tool error.
func ValidateStatuses(values []string) error {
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

// ValidatePriorities checks every priority against the client-go enum for the
// same reason as ValidateStatuses.
func ValidatePriorities(values []string) error {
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

// JoinCSV renders a validated filter slice as the comma-separated REST query
// value.
func JoinCSV(values []string) string {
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

// ClampLimit applies the REST page-size contract: zero means the default,
// negative values become the minimum and large values become the maximum.
func ClampLimit(limit int) int {
	switch {
	case limit == 0:
		return DefaultLimit
	case limit < MinLimit:
		return MinLimit
	case limit > MaxLimit:
		return MaxLimit
	default:
		return limit
	}
}

// NormalizeSort returns a supported sort key, falling back to newest-first.
func NormalizeSort(sort string) string {
	if clientgo.Sort(sort).IsValid() {
		return sort
	}

	return string(clientgo.DefaultSort)
}
