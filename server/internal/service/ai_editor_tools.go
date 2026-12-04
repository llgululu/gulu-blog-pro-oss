package service

import (
	"encoding/json"
	"fmt"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/aiprovider"
	"io"
	"strings"
)

func editorTools(kind string) []aiprovider.ToolDefinition {
	fields := []string{"title", "summary", "content"}
	if kind == "about" {
		fields = []string{"content"}
	}
	str := map[string]interface{}{"type": "string"}
	object := func(props map[string]interface{}, required []string) map[string]interface{} {
		return map[string]interface{}{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	edit := object(map[string]interface{}{"id": str, "field": map[string]interface{}{"type": "string", "enum": fields}, "action": map[string]interface{}{"type": "string", "enum": []string{"replace", "insert_before", "insert_after", "append", "replace_field"}}, "oldText": str, "instruction": str}, []string{"id", "field", "action", "oldText", "instruction"})
	return []aiprovider.ToolDefinition{
		{Type: "function", Function: aiprovider.FunctionDefinition{Name: "ask_clarifying_question", Description: "信息不足时询问一个必要问题，不修改文章", Parameters: object(map[string]interface{}{"question": str}, []string{"question"})}},
		{Type: "function", Function: aiprovider.FunctionDefinition{Name: "propose_article_edits", Description: "提出明确的文章编辑方案，必须等待用户确认；局部操作 oldText 必须是唯一精确原文，整字段改写必须明确说明", Parameters: object(map[string]interface{}{"summary": str, "edits": map[string]interface{}{"type": "array", "minItems": 1, "maxItems": 6, "items": edit}}, []string{"summary", "edits"})}},
	}
}
func decodeEditorTool(raw string, v interface{}) error {
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if len(raw) > 128<<10 {
		return fmt.Errorf("工具参数过长")
	}
	if e := d.Decode(v); e != nil {
		return fmt.Errorf("工具参数格式无效")
	}
	if d.Decode(new(interface{})) != io.EOF {
		return fmt.Errorf("工具参数必须为单个对象")
	}
	return nil
}
func ResolveEdits(doc ArticleDocument, edits []ArticleEdit) ([]ResolvedEdit, error) {
	if len(edits) == 0 || len(edits) > 6 {
		return nil, fmt.Errorf("一次方案需要 1 至 6 处修改")
	}
	resolved := []ResolvedEdit{}
	ids := map[string]bool{}
	for _, e := range edits {
		if e.ID == "" || len(e.ID) > 100 || ids[e.ID] || strings.TrimSpace(e.Instruction) == "" || len(e.Instruction) > 40000 {
			return nil, fmt.Errorf("编辑标识或要求无效")
		}
		ids[e.ID] = true
		if e.Field != "title" && e.Field != "summary" && e.Field != "content" {
			return nil, fmt.Errorf("不支持的文章字段")
		}
		text := doc.Field(e.Field)
		from, to := 0, 0
		switch e.Action {
		case "replace_field":
			to = len(text)
		case "append":
			from = len(text)
			to = from
		case "replace", "insert_before", "insert_after":
			if e.OldText == "" || strings.Index(text, e.OldText) < 0 || strings.Index(text, e.OldText) != strings.LastIndex(text, e.OldText) {
				return nil, fmt.Errorf("目标原文不存在或不唯一，请明确需要修改的段落")
			}
			from = strings.Index(text, e.OldText)
			to = from + len(e.OldText)
			if e.Action == "insert_before" {
				to = from
			}
			if e.Action == "insert_after" {
				from = to
			}
		default:
			return nil, fmt.Errorf("不支持的编辑动作")
		}
		for _, prev := range resolved {
			if prev.Field == e.Field && (e.Action == "replace_field" || prev.Action == "replace_field" || (from <= prev.To && to >= prev.From)) {
				return nil, fmt.Errorf("修改范围重叠，请分开操作")
			}
		}
		resolved = append(resolved, ResolvedEdit{ArticleEdit: e, From: from, To: to})
	}
	return resolved, nil
}

func validateDocumentEdits(kind string, edits []ArticleEdit) error {
	if kind == "about" {
		for _, edit := range edits {
			if edit.Field != "content" {
				return fmt.Errorf("关于页仅允许修改正文")
			}
		}
	}
	return nil
}
