package service

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

const pipelineLogLimit = 50000
const pipelineHTTPResponseLimit = 1024 * 1024

// Copy before passing data to scripts: scripts must not mutate live request maps
// or receive credentials. JSON also normalizes nested structs and typed slices.
func pipelineData(data map[string]interface{}) map[string]interface{} {
	encoded, err := json.Marshal(data)
	if err != nil {
		return map[string]interface{}{}
	}
	var result map[string]interface{}
	if json.Unmarshal(encoded, &result) != nil || result == nil {
		return map[string]interface{}{}
	}
	cleanPipelineValue(result)
	return result
}

func cleanPipelineValue(value interface{}) {
	switch v := value.(type) {
	case map[string]interface{}:
		for key, item := range v {
			name := strings.ToLower(strings.NewReplacer("_", "", "-", "", ".", "").Replace(key))
			if strings.Contains(name, "password") || strings.Contains(name, "secret") ||
				(strings.HasSuffix(name, "token") && name != "baidutongjitoken") || name == "authorization" || name == "cookie" ||
				name == "setcookie" || name == "email" || name == "apikey" || name == "s3accesskey" || name == "accesskey" {
				delete(v, key)
				continue
			}
			cleanPipelineValue(item)
		}
	case []interface{}:
		for _, item := range v {
			cleanPipelineValue(item)
		}
	}
}

func truncatePipelineText(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	end := limit
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end] + "...(truncated)"
}

func pipelineJSON(data map[string]interface{}) string {
	encoded, err := json.Marshal(pipelineData(data))
	if err != nil {
		return "{}"
	}
	return truncatePipelineText(string(encoded), pipelineLogLimit)
}
