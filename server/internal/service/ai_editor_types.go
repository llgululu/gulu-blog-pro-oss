package service

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

type ArticleDocument struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Content string `json:"content"`
}

func (d ArticleDocument) Field(field string) string {
	switch field {
	case "title":
		return d.Title
	case "summary":
		return d.Summary
	default:
		return d.Content
	}
}
func (d *ArticleDocument) Set(field, text string) {
	switch field {
	case "title":
		d.Title = text
	case "summary":
		d.Summary = text
	case "content":
		d.Content = text
	}
}
func (d ArticleDocument) Hash() string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode([]string{d.Title, d.Summary, d.Content})
	sum := sha256.Sum256(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
	return hex.EncodeToString(sum[:])
}

type ArticleEdit struct {
	ID          string `json:"id"`
	Field       string `json:"field"`
	Action      string `json:"action"`
	OldText     string `json:"oldText"`
	Instruction string `json:"instruction"`
}
type EditProposal struct {
	Summary string        `json:"summary"`
	Edits   []ArticleEdit `json:"edits"`
}
type ResolvedEdit struct {
	ArticleEdit
	From int `json:"-"`
	To   int `json:"-"`
}
type EditorSelection struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Text string `json:"text"`
}
type EditorChatRequest struct {
	DocumentKind   string           `json:"documentKind"`
	Selection      *EditorSelection `json:"selection"`
	Action         string           `json:"action"`
	SessionID      string           `json:"sessionID"`
	ArticleKey     string           `json:"articleKey"`
	RequestID      string           `json:"requestID"`
	ModelID        string           `json:"modelID"`
	Document       ArticleDocument  `json:"document"`
	Instruction    string           `json:"instruction"`
	ContinuationID string           `json:"continuationID"`
	ApprovalID     string           `json:"approvalID"`
}
type UIEvent map[string]interface{}
type EditorEditEvent struct {
	RequestID    string       `json:"requestID"`
	ToolCallID   string       `json:"toolCallID"`
	EditID       string       `json:"editID"`
	Field        string       `json:"field"`
	Stage        string       `json:"stage"`
	Text         string       `json:"text,omitempty"`
	Code         string       `json:"code,omitempty"`
	Edit         *ArticleEdit `json:"edit,omitempty"`
	DocumentHash string       `json:"documentHash,omitempty"`
}

func validateEditorRequest(r EditorChatRequest) error {
	if r.DocumentKind != "" && r.DocumentKind != "article" && r.DocumentKind != "about" {
		return fmt.Errorf("不支持的文档类型")
	}
	if r.DocumentKind == "about" && (r.Document.Title != "" || r.Document.Summary != "") {
		return fmt.Errorf("关于页仅支持正文")
	}
	if r.Selection != nil {
		sel := r.Selection
		units := utf16.Encode([]rune(r.Document.Content))
		if sel.From < 0 || sel.To < sel.From || sel.To > len(units) || string(utf16.Decode(units[sel.From:sel.To])) != sel.Text {
			return fmt.Errorf("选区与当前正文不一致")
		}
	}

	for _, v := range []string{r.SessionID, r.ArticleKey, r.RequestID, r.ModelID} {
		if v == "" || len(v) > 100 {
			return fmt.Errorf("会话参数无效")
		}
	}
	if r.Action != "message" && r.Action != "approve" && r.Action != "reject" && r.Action != "continue" {
		return fmt.Errorf("会话动作无效")
	}
	if utf8.RuneCountInString(r.Document.Content) > 50000 || utf8.RuneCountInString(r.Instruction) > 10000 || len(r.Document.Title) > 4096 || len(r.Document.Summary) > 32768 {
		return fmt.Errorf("文章或指令超过长度限制")
	}
	if r.Action == "message" && strings.TrimSpace(r.Instruction) == "" {
		return fmt.Errorf("请输入创作要求")
	}
	return nil
}
