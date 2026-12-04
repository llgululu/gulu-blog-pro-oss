package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

// DataAccessProvider exposes read-only blog data and HTTP helpers to JS scripts.
type DataAccessProvider struct {
	articleRepo  *repository.ArticleRepository
	categoryRepo *repository.CategoryRepository
	tagRepo      *repository.TagRepository
	commentRepo  *repository.CommentRepository
	configRepo   *repository.SiteConfigRepository
	columnRepo   *repository.ColumnRepository
	mocks        map[string]interface{} // Non-nil means isolated test mode; never access real data or HTTP.
	httpClient   *http.Client
}

func NewDataAccessProvider(
	articleRepo *repository.ArticleRepository,
	categoryRepo *repository.CategoryRepository,
	tagRepo *repository.TagRepository,
	commentRepo *repository.CommentRepository,
	configRepo *repository.SiteConfigRepository,
	columns ...*repository.ColumnRepository,
) *DataAccessProvider {
	provider := &DataAccessProvider{
		articleRepo:  articleRepo,
		categoryRepo: categoryRepo,
		tagRepo:      tagRepo,
		commentRepo:  commentRepo,
		configRepo:   configRepo,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	if len(columns) > 0 {
		provider.columnRepo = columns[0]
	}
	return provider
}

func (d *DataAccessProvider) GetArticle(ctx context.Context, id string) map[string]interface{} {
	if d.mocks != nil {
		return d.mockRecord("articles", id)
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil
	}
	article, err := d.articleRepo.FindByID(ctx, oid)
	if err != nil {
		return nil
	}
	return pipelineData(structToMap(article))
}

func (d *DataAccessProvider) GetCategory(ctx context.Context, id string) map[string]interface{} {
	if d.mocks != nil {
		return d.mockRecord("categories", id)
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil
	}
	cat, err := d.categoryRepo.FindByID(ctx, oid)
	if err != nil {
		return nil
	}
	return structToMap(cat)
}

func (d *DataAccessProvider) GetTag(ctx context.Context, id string) map[string]interface{} {
	if d.mocks != nil {
		return d.mockRecord("tags", id)
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil
	}
	tag, err := d.tagRepo.FindByID(ctx, oid)
	if err != nil {
		return nil
	}
	return structToMap(tag)
}

func (d *DataAccessProvider) GetComment(ctx context.Context, id string) map[string]interface{} {
	if d.mocks != nil {
		return d.mockRecord("comments", id)
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil
	}
	comment, err := d.commentRepo.FindByID(ctx, oid)
	if err != nil {
		return nil
	}
	data := structToMap(comment)
	delete(data, "email")
	return pipelineData(data)
}

func (d *DataAccessProvider) GetColumn(ctx context.Context, id string) map[string]interface{} {
	if d.mocks != nil {
		return d.mockRecord("columns", id)
	}
	if d.columnRepo == nil {
		return nil
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil
	}
	column, err := d.columnRepo.FindByID(ctx, oid)
	if err != nil {
		return nil
	}
	data := structToMap(column)
	data["article_ids"] = column.ArticleIDs
	return pipelineData(data)
}

func (d *DataAccessProvider) GetSiteConfig(ctx context.Context) map[string]interface{} {
	result := make(map[string]interface{})
	if d.mocks != nil {
		data, _ := d.mocks["site_config"].(map[string]interface{})
		for _, key := range publicSiteConfigKeys {
			if value, ok := data[key]; ok {
				result[key] = value
			}
		}
		return result
	}
	cfgs, err := d.configRepo.FindByKeys(ctx, publicSiteConfigKeys[:])
	if err != nil {
		return nil
	}
	for key, value := range publicSiteConfig(cfgs) {
		result[key] = value
	}
	return result
}

func (d *DataAccessProvider) mockRecord(group, id string) map[string]interface{} {
	records, _ := d.mocks[group].(map[string]interface{})
	record, _ := records[id].(map[string]interface{})
	if record == nil {
		return nil
	}
	data := pipelineData(record)
	if group == "comments" {
		delete(data, "email")
	}
	return data
}

func (d *DataAccessProvider) HTTPGet(ctx context.Context, url string) map[string]interface{} {
	return d.request(ctx, http.MethodGet, url, "")
}

func (d *DataAccessProvider) HTTPPost(ctx context.Context, url, body string) map[string]interface{} {
	return d.request(ctx, http.MethodPost, url, body)
}

func (d *DataAccessProvider) request(ctx context.Context, method, url, body string) map[string]interface{} {
	if d.mocks != nil {
		response := d.mockRecord("http", method+" "+url)
		if response == nil {
			return map[string]interface{}{"error": "未配置模拟响应：" + method + " " + url, "mock": true}
		}
		response["mock"] = true
		return response
	}
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := d.httpClient.Do(req)
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	defer resp.Body.Close()
	return readHTTPResponse(resp)
}

func readHTTPResponse(resp *http.Response) map[string]interface{} {
	data, err := io.ReadAll(io.LimitReader(resp.Body, pipelineHTTPResponseLimit+1))
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	if len(data) > pipelineHTTPResponseLimit {
		return map[string]interface{}{"error": "HTTP 响应超过 1 MiB", "status_code": resp.StatusCode}
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil || result == nil {
		return map[string]interface{}{
			"status_code": resp.StatusCode,
			"body":        string(data),
		}
	}
	result["status_code"] = resp.StatusCode
	return result
}

func structToMap(v interface{}) map[string]interface{} {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil
	}
	return m
}

// FormatMap converts a map to JSON string for JS consumption.
func FormatMap(m map[string]interface{}) string {
	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Sprintf("%v", m)
	}
	return string(data)
}
