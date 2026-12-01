package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestListRepositoriesUsesGetWithoutBody(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	var gotContentLength int64

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.EscapedPath()
		gotQuery = r.URL.Query().Encode()
		gotContentLength = r.ContentLength
		_ = json.NewEncoder(w).Encode([]Repository{{
			ID:                7556809,
			Name:              "equinox-agent",
			PathWithNamespace: "junerda/wuyi/equinox-agent",
		}})
	})
	client.OrganizationID = "60d54f3daccf2bbd6659f3ad"

	repos, err := client.ListRepositories(context.Background(), ListRepositoriesOptions{
		Search:  "equinox-agent",
		Page:    2,
		PerPage: 50,
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/oapi/v1/codeup/organizations/60d54f3daccf2bbd6659f3ad/repositories" {
		t.Errorf("path = %q", gotPath)
	}
	if gotQuery != "page=2&perPage=50&search=equinox-agent" {
		t.Errorf("query = %q", gotQuery)
	}
	if gotContentLength != 0 {
		t.Errorf("content length = %d, want 0", gotContentLength)
	}
	if len(repos) != 1 || repos[0].ID != 7556809 {
		t.Fatalf("unexpected repositories: %+v", repos)
	}
}
