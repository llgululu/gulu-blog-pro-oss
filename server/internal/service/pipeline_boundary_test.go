package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

func TestPipelineCredentialsAreNotExposedOrMutated(t *testing.T) {
	input := map[string]interface{}{
		"title": "original", "password": "private-value",
		"nested": map[string]interface{}{"s3_secret_key": "private-value", "summary": "visible"},
	}
	result := NewPipelineExecutor().ExecuteTest(context.Background(), `
		if (event.data.password !== undefined || event.data.nested.s3_secret_key !== undefined) throw new Error('credential leak');
		event.data.title = 'changed';
		console.log(event.data.title);
	`, "article.update.before", input)
	if result.Status != "success" {
		t.Fatalf("execution failed: %#v", result)
	}
	data, ok := result.OutputData["data"].(map[string]interface{})
	if !ok || data["title"] != "changed" {
		t.Fatalf("mutation not returned: %#v", result.OutputData)
	}
	if input["title"] != "original" || input["password"] != "private-value" {
		t.Fatal("script changed request-owned data")
	}
	if strings.Contains(pipelineJSON(input), "private-value") {
		t.Fatal("credentials reached structured log")
	}
}

func TestPipelineMockAPIsAreAvailableWithoutDatabaseOrHTTP(t *testing.T) {
	mocks := map[string]interface{}{
		"columns":     map[string]interface{}{"column-1": map[string]interface{}{"name": "Example"}},
		"site_config": map[string]interface{}{"site_name": "Public", "s3_secret_key": "private"},
		"http":        map[string]interface{}{"POST https://example.com/notify": map[string]interface{}{"status_code": 202}},
	}
	result := NewPipelineExecutor().ExecuteTest(context.Background(), `
		if (blog.getColumn('column-1').name !== 'Example') throw new Error('column mock missing');
		if (blog.getArticle('missing') !== null) throw new Error('missing article must be null');
		if (blog.getSiteConfig().s3_secret_key !== undefined) throw new Error('private config exposed');
		if (blog.httpPost('https://example.com/notify', '{}').status_code !== 202) throw new Error('HTTP mock missing');
		if (!blog.httpGet('https://unconfigured.invalid').error) throw new Error('missing HTTP mock must fail');
	`, "manual", nil, mocks)
	if result.Status != "success" {
		t.Fatalf("mock execution failed: %#v", result)
	}
}

func TestPipelineAbortStopsRemainingScript(t *testing.T) {
	result := NewPipelineExecutor().ExecuteTest(context.Background(), `abort('stop'); console.log('must not run');`, "column.delete.before", nil)
	if result.Status != "aborted" || result.ConsoleLog != "" {
		t.Fatalf("abort did not stop execution: %#v", result)
	}
}

type pipelineRoundTripFunc func(*http.Request) (*http.Response, error)

func (f pipelineRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPipelineHTTPRequestReceivesExecutionCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	provider := &DataAccessProvider{httpClient: &http.Client{Transport: pipelineRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Context().Err() == nil {
			t.Fatal("request lost the execution context")
		}
		return nil, r.Context().Err()
	})}}
	result := NewPipelineExecutor().Execute(ctx, &model.Pipeline{Code: `blog.httpGet('https://example.com');`}, Event{Name: "manual"}, provider)
	if result.Status != "timeout" {
		t.Fatalf("cancelled execution reported success: %#v", result)
	}
}

func TestPipelineHTTPResponseBoundaries(t *testing.T) {
	large := &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", pipelineHTTPResponseLimit+1)))}
	if readHTTPResponse(large)["error"] == nil {
		t.Fatal("oversized HTTP response accepted")
	}
	nullJSON := &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("null"))}
	if readHTTPResponse(nullJSON)["body"] != "null" {
		t.Fatal("JSON null was not handled as a body")
	}
}
