package observability

import (
	"regexp"
	"strings"
)

const Redacted = "[Redacted]"

var sensitiveKey = regexp.MustCompile(`(?i)^(authorization|x-api-key|x-internal-key|cookie|set-cookie|wstoken|token|access_token|refresh_token|client_secret|password|api[_-]?key|database_url|token_encryption_key|clerk_secret_key|mcp_api_key|internal_api_key)$`)

func ScrubObject(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}
	out := make(map[string]any, len(input))
	for k, v := range input {
		out[k] = scrubValue(k, v)
	}
	return out
}

func scrubValue(key string, value any) any {
	if value == nil {
		return nil
	}
	if sensitiveKey.MatchString(key) {
		return Redacted
	}
	switch v := value.(type) {
	case string:
		if strings.HasPrefix(strings.ToLower(v), "bearer ") {
			return "Bearer [Redacted]"
		}
		return v
	case map[string]any:
		return ScrubObject(v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = scrubValue("", item)
		}
		return out
	default:
		return value
	}
}

func ContainsSecret(payload string) bool {
	lower := strings.ToLower(payload)
	return strings.Contains(lower, "wstoken") || strings.Contains(lower, "authorization")
}
