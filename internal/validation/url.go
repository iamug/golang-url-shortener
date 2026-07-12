package validation

import (
	"net/url"
	"strings"
)

// IsValidUrl checks if a string is a valid URL.
func IsValidUrl(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}

	// Optionally enforce http/https schemes
	if !strings.HasPrefix(u.Scheme, "http") {
		return false
	}

	return true
}
