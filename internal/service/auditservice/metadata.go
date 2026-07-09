package auditservice

import (
	"encoding/json"
	"strings"

	"gorm.io/datatypes"
)

var sensitiveMetadataKeys = map[string]struct{}{
	"access_token":         {},
	"api_key":              {},
	"key":                  {},
	"key_hash":             {},
	"password":             {},
	"password_hash":        {},
	"refresh_token":        {},
	"session":              {},
	"session_hash":         {},
	"token":                {},
	"x-service-key":        {},
	"x_service_key":        {},
	"authorization":        {},
	"authorization_header": {},
}

func SafeMetadata(metadata map[string]any) datatypes.JSON {
	if len(metadata) == 0 {
		return jsonDefault(nil)
	}

	value, err := json.Marshal(sanitizeMetadataMap(metadata))
	if err != nil {
		return jsonDefault(nil)
	}

	return datatypes.JSON(value)
}

func MergeMetadata(existing datatypes.JSON, metadata map[string]any) datatypes.JSON {
	merged := make(map[string]any)
	if len(existing) > 0 {
		_ = json.Unmarshal(existing, &merged)
	}
	for key, value := range metadata {
		merged[key] = value
	}

	return SafeMetadata(merged)
}

func sanitizeMetadataJSON(value datatypes.JSON) datatypes.JSON {
	metadata := make(map[string]any)
	if len(value) == 0 {
		return jsonDefault(nil)
	}
	if err := json.Unmarshal(value, &metadata); err != nil {
		return jsonDefault(nil)
	}

	return SafeMetadata(metadata)
}

func sanitizeMetadataMap(metadata map[string]any) map[string]any {
	safe := make(map[string]any, len(metadata))
	for key, value := range metadata {
		if _, ok := sensitiveMetadataKeys[strings.ToLower(strings.TrimSpace(key))]; ok {
			continue
		}
		safe[key] = sanitizeMetadataValue(value)
	}

	return safe
}

func sanitizeMetadataValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return sanitizeMetadataMap(typed)
	case []any:
		safe := make([]any, 0, len(typed))
		for _, item := range typed {
			safe = append(safe, sanitizeMetadataValue(item))
		}
		return safe
	default:
		return value
	}
}
