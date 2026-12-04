package stats

import (
	"context"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/mongo"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

// PageviewChan 承接前端页面浏览埋点，异步批量写入 MongoDB。
var PageviewChan = make(chan model.Pageview, 1000)

// StartPageviewWorker 消费 PageviewChan 并批量写库，ctx 取消时退出。
func StartPageviewWorker(ctx context.Context, db *mongo.Database) {
	coll := db.Collection(model.PageviewCollection)

	go func() {
		batch := make([]interface{}, 0, batchSize)
		ticker := time.NewTicker(flushInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				if len(batch) > 0 {
					flushPageviews(ctx, coll, batch)
				}
				log.Info().Int("remaining", len(batch)).Msg("Pageview worker stopped")
				return

			case entry := <-PageviewChan:
				batch = append(batch, entry)
				if len(batch) >= batchSize {
					batch = flushPageviews(ctx, coll, batch)
				}

			case <-ticker.C:
				if len(batch) > 0 {
					batch = flushPageviews(ctx, coll, batch)
				}
			}
		}
	}()

	log.Info().Msg("Pageview worker started")
}

func flushPageviews(ctx context.Context, coll *mongo.Collection, batch []interface{}) []interface{} {
	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if _, err := coll.InsertMany(writeCtx, batch); err != nil {
		log.Error().Err(err).Int("count", len(batch)).Msg("Failed to flush pageviews")
	} else {
		log.Debug().Int("count", len(batch)).Msg("Flushed pageviews")
	}
	return batch[:0]
}

// 常见爬虫/自动化工具的 UA 特征，命中则丢弃埋点。
var botUAFragments = []string{
	"bot", "crawler", "spider", "slurp", "curl/", "wget/",
	"bingpreview", "lighthouse", "headlesschrome", "phantomjs",
	"python-requests", "go-http-client", "java/", "okhttp",
}

func IsBotUA(ua string) bool {
	lower := strings.ToLower(ua)
	for _, fragment := range botUAFragments {
		if strings.Contains(lower, fragment) {
			return true
		}
	}
	return false
}

// 搜索引擎域名特征，按 referer 主机匹配（覆盖国内外主流引擎）。
var searchHostFragments = []string{
	"google.", "bing.com", "baidu.com", "sogou.com", "so.com",
	"sm.cn", "duckduckgo.com", "yandex.", "search.naver", "ecosia.org", "qwant.com",
}

// SourceKind 是流量来源的分类结果。
type SourceKind int

const (
	SourceSearch SourceKind = iota
	SourceDirect
	SourceExternal
	SourceInternal
)

// ClassifyReferer 按 referer 主机分类流量来源：
// internal=true 为 SPA 站内跳转；空 referer 为直接访问；
// 命中搜索引擎域名为搜索流量；其余为外部链接。
func ClassifyReferer(referer string, internal bool) SourceKind {
	if internal {
		return SourceInternal
	}
	ref := strings.TrimSpace(strings.ToLower(referer))
	if ref == "" || ref == "/" {
		return SourceDirect
	}
	host := extractHost(ref)
	for _, fragment := range searchHostFragments {
		if strings.Contains(host, fragment) {
			return SourceSearch
		}
	}
	return SourceExternal
}

func extractHost(rawURL string) string {
	s := rawURL
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "@"); i >= 0 { // 去掉 userinfo
		s = s[i+1:]
	}
	if i := strings.Index(s, ":"); i >= 0 { // 去掉端口
		s = s[:i]
	}
	return s
}
