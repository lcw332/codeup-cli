package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// newTestClient 返回指向 httptest 服务器的客户端。
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)

	c := NewClient(strings.TrimPrefix(srv.URL, "https://"), "pt-test-token", "")
	c.httpClient = srv.Client()
	return c
}

func TestCreateMergeRequestCentral(t *testing.T) {
	var gotPath, gotToken string
	var gotBody map[string]any

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		gotToken = r.Header.Get("x-yunxiao-token")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"localId": 7,
			"title":   "mr title",
			"status":  "UNDER_REVIEW",
			"webUrl":  "https://example.com/change/7",
		})
	})
	client.OrganizationID = "60d54f3daccf2bbd6659f3ad"

	mr, err := client.CreateMergeRequest(context.Background(), "myorg/DemoRepo", &CreateMergeRequestOptions{
		Title:           "mr title",
		SourceBranch:    "demo-branch",
		SourceProjectID: 2813489,
		TargetBranch:    "master",
		TargetProjectID: 2813489,
		ReviewerUserIDs: []string{"62c795xxxb468af8"},
	})
	if err != nil {
		t.Fatal(err)
	}

	wantPath := "/oapi/v1/codeup/organizations/60d54f3daccf2bbd6659f3ad/repositories/myorg%2FDemoRepo/changeRequests"
	if gotPath != wantPath {
		t.Errorf("path = %q, want %q", gotPath, wantPath)
	}
	if gotToken != "pt-test-token" {
		t.Errorf("token header = %q", gotToken)
	}
	if gotBody["sourceProjectId"] != float64(2813489) || gotBody["targetBranch"] != "master" {
		t.Errorf("unexpected body: %v", gotBody)
	}
	if _, ok := gotBody["description"]; ok {
		t.Error("空 description 不应出现在请求体中")
	}
	if mr.LocalID != 7 || mr.Status != "UNDER_REVIEW" {
		t.Errorf("unexpected result: %+v", mr)
	}
}

func TestCreateMergeRequestRegion(t *testing.T) {
	var gotPath string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(map[string]any{"localId": 1})
	})

	if _, err := client.CreateMergeRequest(context.Background(), "2813489", &CreateMergeRequestOptions{
		Title: "t", SourceBranch: "a", TargetBranch: "b", SourceProjectID: 1, TargetProjectID: 1,
	}); err != nil {
		t.Fatal(err)
	}

	wantPath := "/oapi/v1/codeup/repositories/2813489/changeRequests"
	if gotPath != wantPath {
		t.Errorf("path = %q, want %q", gotPath, wantPath)
	}
}

func TestCreateMergeRequestAPIError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errorCode":"AccessDenied","errorMessage":"无权限","requestId":"req-123"}`))
	})

	_, err := client.CreateMergeRequest(context.Background(), "1", &CreateMergeRequestOptions{
		Title: "t", SourceBranch: "a", TargetBranch: "b", SourceProjectID: 1, TargetProjectID: 1,
	})
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 403 || apiErr.Code != "AccessDenied" || apiErr.RequestID != "req-123" {
		t.Errorf("unexpected APIError: %+v", apiErr)
	}
}

func TestUpdateMergeRequestCentral(t *testing.T) {
	var gotMethod, gotPath, gotToken string
	var gotBody map[string]any

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.EscapedPath()
		gotToken = r.Header.Get("x-yunxiao-token")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{"result": true})
	})
	client.OrganizationID = "60d54f3daccf2bbd6659f3ad"

	title := "new title"
	description := "new description"
	result, err := client.UpdateMergeRequest(context.Background(), "myorg/DemoRepo", 15, &UpdateMergeRequestOptions{
		Title:       &title,
		Description: &description,
	})
	if err != nil {
		t.Fatal(err)
	}

	wantPath := "/oapi/v1/codeup/organizations/60d54f3daccf2bbd6659f3ad/repositories/myorg%2FDemoRepo/changeRequests/15"
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != wantPath {
		t.Errorf("path = %q, want %q", gotPath, wantPath)
	}
	if gotToken != "pt-test-token" {
		t.Errorf("token header = %q", gotToken)
	}
	if gotBody["title"] != title || gotBody["description"] != description {
		t.Errorf("unexpected body: %v", gotBody)
	}
	if !result.Result {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestUpdateMergeRequestClearsDescription(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.EscapedPath()
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{"result": true})
	})

	description := ""
	result, err := client.UpdateMergeRequest(context.Background(), "2813489", 1, &UpdateMergeRequestOptions{
		Description: &description,
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/oapi/v1/codeup/repositories/2813489/changeRequests/1" {
		t.Errorf("path = %q", gotPath)
	}
	if value, ok := gotBody["description"]; !ok || value != "" {
		t.Errorf("description should be present and empty, body: %v", gotBody)
	}
	if _, ok := gotBody["title"]; ok {
		t.Errorf("title should be omitted, body: %v", gotBody)
	}
	if !result.Result {
		t.Errorf("unexpected result: %+v", result)
	}
}
func TestGetMergeRequest(t *testing.T) {
	var gotMethod, gotPath string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"localId": 15,
			"title":   "PR title",
			"status":  "UNDER_REVIEW",
		})
	})

	mr, err := client.GetMergeRequest(context.Background(), "2813489", 15)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/oapi/v1/codeup/repositories/2813489/changeRequests/15" {
		t.Errorf("path = %q", gotPath)
	}
	if mr.LocalID != 15 || mr.Title != "PR title" {
		t.Errorf("unexpected result: %+v", mr)
	}
}

func TestMergeRequestLifecycleActions(t *testing.T) {
	tests := []struct {
		name   string
		action string
		call   func(context.Context, *Client) (*MergeRequestActionResult, error)
	}{
		{
			name:   "close",
			action: "close",
			call: func(ctx context.Context, client *Client) (*MergeRequestActionResult, error) {
				return client.CloseMergeRequest(ctx, "myorg/DemoRepo", 15)
			},
		},
		{
			name:   "reopen",
			action: "reopen",
			call: func(ctx context.Context, client *Client) (*MergeRequestActionResult, error) {
				return client.ReopenMergeRequest(ctx, "myorg/DemoRepo", 15)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotContentLength int64
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.EscapedPath()
				gotContentLength = r.ContentLength
				_ = json.NewEncoder(w).Encode(map[string]any{"result": true})
			})
			client.OrganizationID = "60d54f3daccf2bbd6659f3ad"

			result, err := tt.call(context.Background(), client)
			if err != nil {
				t.Fatal(err)
			}
			wantPath := "/oapi/v1/codeup/organizations/60d54f3daccf2bbd6659f3ad/repositories/myorg%2FDemoRepo/changeRequests/15/" + tt.action
			if gotMethod != http.MethodPost {
				t.Errorf("method = %q, want POST", gotMethod)
			}
			if gotPath != wantPath {
				t.Errorf("path = %q, want %q", gotPath, wantPath)
			}
			if gotContentLength != 0 {
				t.Errorf("content length = %d, want 0", gotContentLength)
			}
			if !result.Result {
				t.Errorf("unexpected result: %+v", result)
			}
		})
	}
}
func TestListMergeRequestsCentral(t *testing.T) {
	var gotMethod, gotPath string
	var gotQuery url.Values
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.EscapedPath()
		gotQuery = r.URL.Query()
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"localId":        15,
				"projectId":      2813489,
				"title":          "feat: login",
				"state":          "UNDER_REVIEW",
				"workInProgress": true,
				"sourceBranch":   "feat/login",
				"targetBranch":   "master",
				"updatedAt":      "2026-12-02T10:00:00Z",
			},
		})
	})
	client.OrganizationID = "60d54f3daccf2bbd6659f3ad"

	items, err := client.ListMergeRequests(context.Background(), ListMergeRequestsOptions{
		ProjectIDs:  []string{"2813489", "myorg/DemoRepo"},
		AuthorIDs:   []string{"author-1"},
		ReviewerIDs: []string{"reviewer-1", "reviewer-2"},
		State:       "opened",
		Search:      "login",
		Page:        2,
		PerPage:     50,
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/oapi/v1/codeup/organizations/60d54f3daccf2bbd6659f3ad/changeRequests" {
		t.Errorf("path = %q", gotPath)
	}
	wantQuery := map[string]string{
		"page":        "2",
		"perPage":     "50",
		"projectIds":  "2813489,myorg/DemoRepo",
		"authorIds":   "author-1",
		"reviewerIds": "reviewer-1,reviewer-2",
		"state":       "opened",
		"search":      "login",
	}
	for key, want := range wantQuery {
		if got := gotQuery.Get(key); got != want {
			t.Errorf("query %s = %q, want %q", key, got, want)
		}
	}
	if len(items) != 1 || items[0].LocalID != 15 || !items[0].WorkInProgress || items[0].State != "UNDER_REVIEW" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestListMergeRequestsRegion(t *testing.T) {
	var gotPath string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode([]MergeRequestListItem{})
	})

	if _, err := client.ListMergeRequests(context.Background(), ListMergeRequestsOptions{}); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/oapi/v1/codeup/changeRequests" {
		t.Errorf("path = %q", gotPath)
	}
}
