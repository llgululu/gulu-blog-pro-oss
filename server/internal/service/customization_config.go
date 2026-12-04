package service

import (
	"bytes"
	"encoding/json"
	"fmt"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

func parseCustomizationConfig(raw string) (model.CustomizationConfig, error) {
	var config model.CustomizationConfig
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return config, fmt.Errorf("定制化配置必须是有效的 JSON 对象")
	}
	if len(fields) != 4 {
		return config, fmt.Errorf("定制化配置必须包含 enabled、html、css、js 四个字段")
	}
	for _, key := range []string{"enabled", "html", "css", "js"} {
		value, exists := fields[key]
		if !exists || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return config, fmt.Errorf("定制化配置字段 %s 缺失或类型错误", key)
		}
		if key == "enabled" {
			if err := json.Unmarshal(value, &config.Enabled); err != nil {
				return config, fmt.Errorf("定制化配置 enabled 必须是布尔值")
			}
			continue
		}
		var code string
		if err := json.Unmarshal(value, &code); err != nil {
			return config, fmt.Errorf("定制化配置 %s 必须是字符串", key)
		}
		if len(code) > model.CustomizationCodeMaxBytes {
			return config, fmt.Errorf("定制化配置 %s 不能超过 128 KiB", key)
		}
		switch key {
		case "html":
			config.HTML = code
		case "css":
			config.CSS = code
		case "js":
			config.JS = code
		}
	}
	return config, nil
}

func publicCustomizationConfig(raw string, exists bool) string {
	config := model.CustomizationConfig{Enabled: true}
	if exists {
		var err error
		config, err = parseCustomizationConfig(raw)
		if err != nil || !config.Enabled {
			config = model.CustomizationConfig{}
		}
	}
	encoded, _ := json.Marshal(config)
	return string(encoded)
}
