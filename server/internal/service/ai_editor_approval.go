package service

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/aiprovider"
	"time"
)

type editorCheckpoint struct {
	DocumentKind   string `json:",omitempty"`
	ArticleKey     string
	ModelID        string
	ConfigRevision int64
	DocumentHash   string
	Messages       []aiprovider.Message
	ApprovalID     string
	ToolCallID     string
	Proposal       EditProposal
	CompletedEdits int
	Continuation   *editorContinuation
	Status         string
}
type editorSessionStore struct{ redis *redis.Client }

func (s editorSessionStore) key(admin, session string) string {
	return "ai:editor:" + admin + ":" + session
}
func (s editorSessionStore) load(ctx context.Context, admin, session string) (editorCheckpoint, error) {
	var cp editorCheckpoint
	raw, e := s.redis.Get(ctx, s.key(admin, session)).Bytes()
	if errors.Is(e, redis.Nil) {
		return cp, nil
	}
	if e != nil {
		return cp, errors.New("AI 会话状态暂时不可用")
	}
	e = json.Unmarshal(raw, &cp)
	return cp, e
}
func (s editorSessionStore) save(ctx context.Context, admin, session string, cp editorCheckpoint) error {
	b, e := json.Marshal(cp)
	if e != nil {
		return e
	}
	return s.redis.Set(ctx, s.key(admin, session), b, 15*time.Minute).Err()
}

// Atomic compare-and-set consumes the precise checkpoint, never a client copy.
func (s editorSessionStore) consume(ctx context.Context, admin, session string, cp editorCheckpoint, status string) error {
	before, _ := json.Marshal(cp)
	cp.Status = status
	after, _ := json.Marshal(cp)
	n, e := s.redis.Eval(ctx, `if redis.call('get',KEYS[1]) == ARGV[1] then redis.call('set',KEYS[1],ARGV[2],'EX',900);return 1 else return 0 end`, []string{s.key(admin, session)}, string(before), string(after)).Int()
	if e != nil || n != 1 {
		return errors.New("方案已失效或已处理，请重新提出要求")
	}
	return nil
}

type editorPendingEdit struct {
	Edit           ArticleEdit
	From           int
	To             int
	Prefix         string
	OriginalTarget string
}
type editorContinuation struct {
	ID        string
	Document  ArticleDocument
	Remaining []editorPendingEdit
}
