package language

import (
	"regexp"
	"strings"
)

var trailingSuffixRE = regexp.MustCompile(`(?i)\s+\[([a-z]{2})\]\s*$`)

var supportedCodes = map[string]struct{}{
	"nl": {}, "de": {}, "fr": {}, "es": {}, "it": {}, "pt": {},
	"sv": {}, "da": {}, "no": {}, "fi": {}, "pl": {}, "ru": {},
	"tr": {}, "hu": {}, "cs": {}, "sk": {}, "ro": {}, "bg": {},
	"hr": {}, "el": {}, "he": {}, "ar": {}, "ja": {}, "ko": {},
	"zh": {}, "en": {},
}

// DetectSuffix returns the supported ISO 639-1 code from a trailing [XX] suffix.
func DetectSuffix(name string) string {
	m := trailingSuffixRE.FindStringSubmatch(name)
	if len(m) < 2 {
		return ""
	}
	code := strings.ToLower(m[1])
	if _, ok := supportedCodes[code]; !ok {
		return ""
	}
	return code
}

// StripSuffix removes a supported trailing [XX] language suffix.
func StripSuffix(name string) string {
	if DetectSuffix(name) == "" {
		return name
	}
	return strings.TrimSpace(trailingSuffixRE.ReplaceAllString(name, ""))
}
