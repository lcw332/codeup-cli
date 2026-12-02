package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// CreateMergeRequestOptions 是创建合并请求的请求体。
type CreateMergeRequestOptions struct {
	Title              string   `json:"title"`
	Description        string   `json:"description,omitempty"`
	SourceBranch       string   `json:"sourceBranch"`
	SourceProjectID    int64    `json:"sourceProjectId"`
	TargetBranch       string   `json:"targetBranch"`
	TargetProjectID    int64    `json:"targetProjectId"`
	ReviewerUserIDs    []string `json:"reviewerUserIds,omitempty"`
	TriggerAIReviewRun bool     `json:"triggerAIReviewRun,omitempty"`
	WorkItemIDs        string   `json:"workItemIds,omitempty"`
}

// UserInfo 是接口返回中的用户信息。
type UserInfo struct {
	Avatar   string `json:"avatar"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	State    string `json:"state"`
	UserID   string `json:"userId"`
	Username string `json:"username"`
}

// Reviewer 是评审人信息。
type Reviewer struct {
	UserInfo
	HasCommented        bool   `json:"hasCommented"`
	HasReviewed         bool   `json:"hasReviewed"`
	ReviewOpinionStatus string `json:"reviewOpinionStatus"`
	ReviewTime          string `json:"reviewTime"`
}

// MergeRequest 是创建合并请求接口的返回结果。
type MergeRequest struct {
	Ahead                          int        `json:"ahead"`
	AllRequirementsPass            bool       `json:"allRequirementsPass"`
	Author                         UserInfo   `json:"author"`
	Behind                         int        `json:"behind"`
	CanRevertOrCherryPick          bool       `json:"canRevertOrCherryPick"`
	ConflictCheckStatus            string     `json:"conflictCheckStatus"`
	CreateFrom                     string     `json:"createFrom"`
	CreateTime                     string     `json:"createTime"`
	Description                    string     `json:"description"`
	DetailURL                      string     `json:"detailUrl"`
	HasReverted                    bool       `json:"hasReverted"`
	LocalID                        int64      `json:"localId"`
	MergedRevision                 string     `json:"mergedRevision"`
	MrType                         string     `json:"mrType"`
	ProjectID                      int64      `json:"projectId"`
	Reviewers                      []Reviewer `json:"reviewers"`
	SourceBranch                   string     `json:"sourceBranch"`
	SourceProjectID                int64      `json:"sourceProjectId"`
	Status                         string     `json:"status"`
	Subscribers                    []UserInfo `json:"subscribers"`
	SupportMergeFastForwardOnly    bool       `json:"supportMergeFastForwardOnly"`
	TargetBranch                   string     `json:"targetBranch"`
	TargetProjectID                int64      `json:"targetProjectId"`
	TargetProjectNameWithNamespace string     `json:"targetProjectNameWithNamespace"`
	TargetProjectPathWithNamespace string     `json:"targetProjectPathWithNamespace"`
	Title                          string     `json:"title"`
	TotalCommentCount              int        `json:"totalCommentCount"`
	UnResolvedCommentCount         int        `json:"unResolvedCommentCount"`
	UpdateTime                     string     `json:"updateTime"`
	WebURL                         string     `json:"webUrl"`
}

// UpdateMergeRequestOptions 是更新合并请求基本信息的请求体。
// 指针字段用于区分“未指定”和“显式清空描述”。
type UpdateMergeRequestOptions struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
}

// UpdateMergeRequestResult 是更新合并请求接口的返回结果。
type UpdateMergeRequestResult struct {
	Result bool `json:"result"`
}

// MergeRequestActionResult 是关闭或重新打开合并请求的返回结果。
type MergeRequestActionResult struct {
	Result bool `json:"result"`
}

// MergeRequestListItem 是合并请求列表项。
type MergeRequestListItem struct {
	Author                 UserInfo   `json:"author"`
	CreatedAt              string     `json:"createdAt"`
	CreationMethod         string     `json:"creationMethod"`
	Description            string     `json:"description"`
	DetailURL              string     `json:"detailUrl"`
	HasConflict            bool       `json:"hasConflict"`
	LocalID                int64      `json:"localId"`
	MergedRevision         string     `json:"mergedRevision"`
	ProjectID              int64      `json:"projectId"`
	Reviewers              []Reviewer `json:"reviewers"`
	SourceBranch           string     `json:"sourceBranch"`
	SourceProjectID        int64      `json:"sourceProjectId"`
	SourceType             string     `json:"sourceType"`
	SSHURL                 string     `json:"sshUrl"`
	State                  string     `json:"state"`
	SupportMergeFFOnly     bool       `json:"supportMergeFFOnly"`
	TargetBranch           string     `json:"targetBranch"`
	TargetProjectID        int64      `json:"targetProjectId"`
	TargetType             string     `json:"targetType"`
	Title                  string     `json:"title"`
	TotalCommentCount      int        `json:"totalCommentCount"`
	UnResolvedCommentCount int        `json:"unResolvedCommentCount"`
	UpdatedAt              string     `json:"updatedAt"`
	WebURL                 string     `json:"webUrl"`
	WorkInProgress         bool       `json:"workInProgress"`
}

// ListMergeRequestsOptions 是列出合并请求的查询参数。
type ListMergeRequestsOptions struct {
	ProjectIDs  []string
	AuthorIDs   []string
	ReviewerIDs []string
	State       string
	Search      string
	Page        int
	PerPage     int
}

// CreateMergeRequest 创建合并请求。
// repositoryID 可以是代码库数字 ID，也可以是全路径（如 org/repo，内部会做 URL 编码）。
func (c *Client) CreateMergeRequest(ctx context.Context, repositoryID string, opts *CreateMergeRequestOptions) (*MergeRequest, error) {
	path := fmt.Sprintf("%s/repositories/%s/changeRequests", c.codeupBasePath(), url.PathEscape(repositoryID))
	var mr MergeRequest
	if err := c.post(ctx, path, opts, &mr); err != nil {
		return nil, err
	}
	return &mr, nil
}

// UpdateMergeRequest 更新合并请求的标题和/或描述。
func (c *Client) UpdateMergeRequest(ctx context.Context, repositoryID string, localID int64, opts *UpdateMergeRequestOptions) (*UpdateMergeRequestResult, error) {
	path := fmt.Sprintf("%s/repositories/%s/changeRequests/%d", c.codeupBasePath(), url.PathEscape(repositoryID), localID)
	var result UpdateMergeRequestResult
	if err := c.put(ctx, path, opts, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetMergeRequest 获取合并请求详情。
func (c *Client) GetMergeRequest(ctx context.Context, repositoryID string, localID int64) (*MergeRequest, error) {
	path := fmt.Sprintf("%s/repositories/%s/changeRequests/%d", c.codeupBasePath(), url.PathEscape(repositoryID), localID)
	var mr MergeRequest
	if err := c.get(ctx, path, &mr); err != nil {
		return nil, err
	}
	return &mr, nil
}

// CloseMergeRequest 关闭合并请求。
func (c *Client) CloseMergeRequest(ctx context.Context, repositoryID string, localID int64) (*MergeRequestActionResult, error) {
	path := fmt.Sprintf("%s/repositories/%s/changeRequests/%d/close", c.codeupBasePath(), url.PathEscape(repositoryID), localID)
	var result MergeRequestActionResult
	if err := c.post(ctx, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ReopenMergeRequest 重新打开已关闭的合并请求。
func (c *Client) ReopenMergeRequest(ctx context.Context, repositoryID string, localID int64) (*MergeRequestActionResult, error) {
	path := fmt.Sprintf("%s/repositories/%s/changeRequests/%d/reopen", c.codeupBasePath(), url.PathEscape(repositoryID), localID)
	var result MergeRequestActionResult
	if err := c.post(ctx, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListMergeRequests 列出合并请求，支持按代码库、状态、标题、作者和评审人筛选。
func (c *Client) ListMergeRequests(ctx context.Context, opts ListMergeRequestsOptions) ([]MergeRequestListItem, error) {
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	perPage := opts.PerPage
	if perPage <= 0 {
		perPage = 20
	}

	q := url.Values{}
	q.Set("page", strconv.Itoa(page))
	q.Set("perPage", strconv.Itoa(perPage))
	if len(opts.ProjectIDs) > 0 {
		q.Set("projectIds", strings.Join(opts.ProjectIDs, ","))
	}
	if len(opts.AuthorIDs) > 0 {
		q.Set("authorIds", strings.Join(opts.AuthorIDs, ","))
	}
	if len(opts.ReviewerIDs) > 0 {
		q.Set("reviewerIds", strings.Join(opts.ReviewerIDs, ","))
	}
	if opts.State != "" {
		q.Set("state", opts.State)
	}
	if opts.Search != "" {
		q.Set("search", opts.Search)
	}

	path := fmt.Sprintf("%s/changeRequests?%s", c.codeupBasePath(), q.Encode())
	var items []MergeRequestListItem
	if err := c.get(ctx, path, &items); err != nil {
		return nil, err
	}
	return items, nil
}
