package crypto

import "strings"

func MaskAPIKey(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	runes := []rune(trimmed)
	n := len(runes)

	if n <= 8 {
		return "••••••••"
	}
	if n < 16 {
		return string(runes[:3]) + "••••" + string(runes[n-3:])
	}

	return string(runes[:6]) + "••••" + string(runes[n-4:])
}
