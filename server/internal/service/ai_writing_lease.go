package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"github.com/redis/go-redis/v9"
	"time"
)

type WritingLease struct{ redis *redis.Client }
type LeaseHandle struct {
	redis      *redis.Client
	key, owner string
}

func NewWritingLease(r *redis.Client) *WritingLease { return &WritingLease{r} }
func (l *WritingLease) Acquire(ctx context.Context, id string) (LeaseHandle, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return LeaseHandle{}, e
	}
	h := LeaseHandle{l.redis, "ai:writing:" + id, hex.EncodeToString(b)}
	ok, e := l.redis.SetNX(ctx, h.key, h.owner, 60*time.Second).Result()
	if e != nil {
		return h, errors.New("AI 并发状态暂时不可用")
	}
	if !ok {
		return h, errors.New("已有创作正在进行，请先停止或稍后再试")
	}
	return h, nil
}
func (h LeaseHandle) Renew(ctx context.Context) error {
	n, e := h.redis.Eval(ctx, `if redis.call('get',KEYS[1]) == ARGV[1] then return redis.call('expire',KEYS[1],60) else return 0 end`, []string{h.key}, h.owner).Int()
	if e != nil || n != 1 {
		return errors.New("AI 创作租约已失效")
	}
	return nil
}
func (h LeaseHandle) Release(ctx context.Context) error {
	return h.redis.Eval(ctx, `if redis.call('get',KEYS[1]) == ARGV[1] then return redis.call('del',KEYS[1]) else return 0 end`, []string{h.key}, h.owner).Err()
}
