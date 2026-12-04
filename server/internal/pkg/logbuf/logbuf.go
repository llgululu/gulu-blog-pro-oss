// Package logbuf 提供一个内存环形缓冲，捕获 zerolog 的 JSON 日志事件，
// 供后台「系统日志」页面实时查看，不落盘、不改变原有控制台输出。
package logbuf

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Entry 是一条可供展示的系统日志。
type Entry struct {
	Seq     int64  `json:"seq"`              // 递增序号，前端增量拉取的游标
	Time    string `json:"time"`             // 展示用时间
	Level   string `json:"level"`            // debug/info/warn/error
	Message string `json:"message"`          // 主消息
	Fields  string `json:"fields,omitempty"` // 其余字段 k=v 拼接
}

// Buffer 是线程安全的日志环形缓冲，实现 io.Writer 接收 zerolog JSON 行。
type Buffer struct {
	mu      sync.Mutex
	entries []Entry
	next    int64
	max     int
}

// New 创建容量为 max 的日志缓冲。
func New(max int) *Buffer {
	return &Buffer{entries: make([]Entry, 0, max), max: max}
}

// Default 是全进程共享的日志缓冲（单进程博客够用）。
var Default = New(500)

// Write 解析一行 zerolog JSON 并入缓冲；解析失败按原样存为 info，保证不丢日志。
func (b *Buffer) Write(p []byte) (int, error) {
	line := strings.TrimSpace(string(p))
	if line == "" {
		return len(p), nil
	}
	entry := Entry{Level: "info", Message: line}
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(line), &raw); err == nil {
		if lv, ok := raw["level"].(string); ok {
			entry.Level = lv
		}
		if msg, ok := raw["message"].(string); ok {
			entry.Message = msg
		}
		entry.Time = formatLogTime(raw["time"])
		keys := make([]string, 0, len(raw))
		for k := range raw {
			if k == "level" || k == "time" || k == "message" {
				continue
			}
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var sb strings.Builder
		for _, k := range keys {
			if sb.Len() > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(k)
			sb.WriteByte('=')
			sb.WriteString(fmt.Sprintf("%v", raw[k]))
		}
		entry.Fields = sb.String()
	} else {
		entry.Time = time.Now().Format("15:04:05")
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	entry.Seq = b.next
	b.next++
	b.entries = append(b.entries, entry)
	if len(b.entries) > b.max {
		b.entries = b.entries[len(b.entries)-b.max:]
	}
	return len(p), nil
}

// Since 返回序号大于 after 的日志（最多 limit 条）与当前最新序号。
func (b *Buffer) Since(after int64, limit int) ([]Entry, int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	latest := b.next - 1
	result := make([]Entry, 0)
	for i := len(b.entries) - 1; i >= 0; i-- {
		if b.entries[i].Seq <= after {
			break
		}
		result = append(result, b.entries[i])
		if len(result) >= limit {
			break
		}
	}
	// 反转为时间正序
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result, latest
}

func formatLogTime(v interface{}) string {
	switch t := v.(type) {
	case string:
		if ts, err := time.Parse(time.RFC3339, t); err == nil {
			return ts.Format("01-02 15:04:05")
		}
		return t
	case float64:
		return time.Unix(int64(t), 0).Format("01-02 15:04:05")
	case json.Number:
		if f, err := t.Float64(); err == nil {
			return time.Unix(int64(f), 0).Format("01-02 15:04:05")
		}
	}
	return time.Now().Format("01-02 15:04:05")
}
