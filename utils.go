package ouija

import (
	"fmt"
	"regexp"
	"strings"
)

// normalizeMac removes separators and converts to uppercase
// Accepts formats like: AA:BB:CC:DD:EE:FF, AA-BB-CC-DD-EE-FF, AABBCCDDEEFF
func normalizeMac(mac string) (string, error) {
	if mac == "" {
		return "", fmt.Errorf("MAC address cannot be empty")
	}

	// Remove common separators (: - . spaces)
	normalized := strings.ReplaceAll(mac, ":", "")
	normalized = strings.ReplaceAll(normalized, "-", "")
	normalized = strings.ReplaceAll(normalized, ".", "")
	normalized = strings.ReplaceAll(normalized, " ", "")

	// Convert to uppercase
	normalized = strings.ToUpper(normalized)

	// Validate that it contains only hexadecimal characters
	hexPattern := regexp.MustCompile("^[0-9A-F]+$")
	if !hexPattern.MatchString(normalized) {
		return "", fmt.Errorf("invalid MAC address: contains non-hexadecimal characters")
	}

	// Check if it has at least 6 characters (3 octets for OUI)
	if len(normalized) < 6 {
		return "", fmt.Errorf("MAC address too short: needs at least 6 hex characters")
	}

	return normalized, nil
}

// extractOUI extracts the first 6 digits (24 bits) from the normalized MAC
func extractOUI(normalizedMac string) string {
	if len(normalizedMac) < 6 {
		return ""
	}
	return normalizedMac[:6]
}

// isValidMacFormat checks if the MAC has a valid format before normalization
func isValidMacFormat(mac string) bool {
	// Accepted patterns:
	// AA:BB:CC:DD:EE:FF (17 chars)
	// AA-BB-CC-DD-EE-FF (17 chars)
	// AABBCCDDEEFF (12 chars)
	// AA BB CC DD EE FF (17 chars)

	patterns := []string{
		`^[0-9A-Fa-f]{2}:[0-9A-Fa-f]{2}:[0-9A-Fa-f]{2}:[0-9A-Fa-f]{2}:[0-9A-Fa-f]{2}:[0-9A-Fa-f]{2}$`,
		`^[0-9A-Fa-f]{2}-[0-9A-Fa-f]{2}-[0-9A-Fa-f]{2}-[0-9A-Fa-f]{2}-[0-9A-Fa-f]{2}-[0-9A-Fa-f]{2}$`,
		`^[0-9A-Fa-f]{12}$`,
		`^[0-9A-Fa-f]{2}\s[0-9A-Fa-f]{2}\s[0-9A-Fa-f]{2}\s[0-9A-Fa-f]{2}\s[0-9A-Fa-f]{2}\s[0-9A-Fa-f]{2}$`,
	}

	for _, pattern := range patterns {
		matched, _ := regexp.MatchString(pattern, mac)
		if matched {
			return true
		}
	}

	return false
}
