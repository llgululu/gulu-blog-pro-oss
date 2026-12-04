// Package baidupush 将新发布文章的 URL 主动推送到百度普通收录 API，
// 加快百度抓取收录。token 未配置或请求失败都静默跳过，绝不影响主流程。
package baidupush

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

// 百度推送 API 官方即 HTTP（该域名无有效 HTTPS 证书）
const pushAPI = "http://data.zz.baidu.com/urls"
const timeout = 8 * time.Second

// PushAsync 异步推送文章 URL；site 配置缺 token 时直接返回。
// slugs 生成 <siteURL>/article/<slug> 列表。
func PushAsync(configRepo *repository.SiteConfigRepository, slugs ...string) {
	if len(slugs) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		token, err := configValue(ctx, configRepo, "baidu_push_token")
		if err != nil || token == "" {
			return
		}
		siteURL, err := configValue(ctx, configRepo, "site_url")
		if err != nil || siteURL == "" {
			log.Warn().Msg("百度推送：未配置站点 URL，跳过")
			return
		}
		siteURL = strings.TrimSuffix(siteURL, "/")
		site := strings.TrimPrefix(strings.TrimPrefix(siteURL, "https://"), "http://")

		urls := make([]string, 0, len(slugs))
		for _, slug := range slugs {
			urls = append(urls, siteURL+"/article/"+slug)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			pushAPI+"?site="+site+"&token="+token,
			bytes.NewBufferString(strings.Join(urls, "\n")))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "text/plain")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Warn().Err(err).Msg("百度推送请求失败")
			return
		}
		defer resp.Body.Close()
		log.Info().Strs("urls", urls).Int("status", resp.StatusCode).Msg("已推送 URL 到百度收录")
	}()
}

func configValue(ctx context.Context, repo *repository.SiteConfigRepository, key string) (string, error) {
	cfg, err := repo.FindByKey(ctx, key)
	if err != nil || cfg == nil {
		return "", err
	}
	return cfg.Value, nil
}
