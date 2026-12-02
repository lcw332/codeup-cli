package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcw332/codeup-cli/internal/api"
)

var prCmd = &cobra.Command{
	Use:     "pr",
	Aliases: []string{"pull-request", "cr"},
	Short:   "管理 PR（Codeup 合并请求）",
}

var prListOpts struct {
	repos      []string
	state      string
	search     string
	authors    []string
	reviewers  []string
	page       int
	perPage    int
	outputJSON bool
}

var prListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出 PR",
	Example: `  codeup pr list --repo 2813489
  codeup pr list --repo myorg/demo-repo --state opened --search login
  codeup pr list --reviewer 62c795xxxb468af8 --page 2 --per-page 50 --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		o := &prListOpts
		if o.page < 1 {
			return fmt.Errorf("--page 必须大于等于 1")
		}
		if o.perPage < 1 || o.perPage > 100 {
			return fmt.Errorf("--per-page 必须在 1 到 100 之间")
		}

		state := strings.ToLower(strings.TrimSpace(o.state))
		switch state {
		case "", "opened", "merged", "closed":
		default:
			return fmt.Errorf("--state 必须是 opened、merged 或 closed")
		}

		client, err := newAPIClient()
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
		defer cancel()

		items, err := client.ListMergeRequests(ctx, api.ListMergeRequestsOptions{
			ProjectIDs:  o.repos,
			AuthorIDs:   o.authors,
			ReviewerIDs: o.reviewers,
			State:       state,
			Search:      o.search,
			Page:        o.page,
			PerPage:     o.perPage,
		})
		if err != nil {
			return err
		}

		if o.outputJSON {
			return printJSON(items)
		}
		if len(items) == 0 {
			fmt.Println("未找到 PR")
			return nil
		}

		fmt.Printf("%-8s  %-10s  %-14s  %-5s  %-40s  %-36s  %s\n", "ID", "代码库", "状态", "WIP", "标题", "分支", "更新")
		fmt.Println(strings.Repeat("-", 132))
		for _, item := range items {
			wip := "-"
			if item.WorkInProgress {
				wip = "WIP"
			}
			updated := item.UpdatedAt
			if len(updated) > 10 {
				updated = updated[:10]
			}
			fmt.Printf("!%-7d  %-10d  %-14s  %-5s  %-40s  %-36s  %s\n",
				item.LocalID,
				item.ProjectID,
				item.State,
				wip,
				item.Title,
				item.SourceBranch+" -> "+item.TargetBranch,
				updated,
			)
		}
		return nil
	},
}

var prCreateOpts struct {
	repo            string
	title           string
	description     string
	sourceBranch    string
	targetBranch    string
	sourceProjectID int64
	targetProjectID int64
	reviewers       []string
	workItemIDs     string
	aiReview        bool
	outputJSON      bool
}

var prCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建 PR",
	Example: `  # 数字 ID 形式的代码库（源/目标库 ID 默认取该 ID）
  codeup pr create --repo 2813489 --source feat/login --target master --title "支持登录"

  # 全路径形式的代码库，需要显式指定源/目标库 ID
  codeup pr create --repo myorg/demo-repo --source-project-id 2813489 --target-project-id 2813489 \
      --source feat/login --target master --title "支持登录" \
      --description "实现登录功能" --reviewer 62c795xxxb468af8 --ai-review`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		o := &prCreateOpts

		// 代码库为数字 ID 时，源/目标库 ID 默认与其一致（同库分支合并的常见场景）。
		if repoID, err := strconv.ParseInt(o.repo, 10, 64); err == nil {
			if o.sourceProjectID == 0 {
				o.sourceProjectID = repoID
			}
			if o.targetProjectID == 0 {
				o.targetProjectID = repoID
			}
		}
		if o.sourceProjectID == 0 || o.targetProjectID == 0 {
			return fmt.Errorf("--repo 不是数字 ID 时，必须显式指定 --source-project-id 和 --target-project-id")
		}

		client, err := newAPIClient()
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 60*time.Second)
		defer cancel()

		mr, err := client.CreateMergeRequest(ctx, o.repo, &api.CreateMergeRequestOptions{
			Title:              o.title,
			Description:        o.description,
			SourceBranch:       o.sourceBranch,
			SourceProjectID:    o.sourceProjectID,
			TargetBranch:       o.targetBranch,
			TargetProjectID:    o.targetProjectID,
			ReviewerUserIDs:    o.reviewers,
			TriggerAIReviewRun: o.aiReview,
			WorkItemIDs:        o.workItemIDs,
		})
		if err != nil {
			return err
		}

		if o.outputJSON {
			return printJSON(mr)
		}

		fmt.Printf("✓ PR 创建成功 !%d\n", mr.LocalID)
		fmt.Printf("  标题:   %s\n", mr.Title)
		fmt.Printf("  分支:   %s -> %s\n", mr.SourceBranch, mr.TargetBranch)
		fmt.Printf("  状态:   %s\n", mr.Status)
		if len(mr.Reviewers) > 0 {
			fmt.Print("  评审人: ")
			for i, r := range mr.Reviewers {
				if i > 0 {
					fmt.Print(", ")
				}
				fmt.Print(r.Name)
			}
			fmt.Println()
		}
		if url := mr.DetailURL; url != "" {
			fmt.Printf("  链接:   %s\n", url)
		} else if mr.WebURL != "" {
			fmt.Printf("  链接:   %s\n", mr.WebURL)
		}
		return nil
	},
}

var prUpdateOpts struct {
	repo        string
	title       string
	description string
	outputJSON  bool
}

var prUpdateCmd = &cobra.Command{
	Use:     "update <PR ID>",
	Aliases: []string{"edit"},
	Short:   "更新 PR 标题或描述",
	Long:    "更新 PR（Codeup 合并请求）的标题和/或描述；至少需要指定 --title 或 --description。",
	Example: `  codeup pr update 15 --repo 2813489 --title "新的标题"
  codeup pr update 15 --repo myorg/demo-repo --description "新的描述" --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		localID, err := parsePRID(args[0])
		if err != nil {
			return err
		}

		titleChanged := cmd.Flags().Changed("title")
		descriptionChanged := cmd.Flags().Changed("description")
		if !titleChanged && !descriptionChanged {
			return fmt.Errorf("至少需要指定 --title 或 --description")
		}

		opts := &api.UpdateMergeRequestOptions{}
		if titleChanged {
			if strings.TrimSpace(prUpdateOpts.title) == "" {
				return fmt.Errorf("--title 不能为空")
			}
			title := prUpdateOpts.title
			opts.Title = &title
		}
		if descriptionChanged {
			description := prUpdateOpts.description
			opts.Description = &description
		}

		client, err := newAPIClient()
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 60*time.Second)
		defer cancel()

		result, err := client.UpdateMergeRequest(ctx, prUpdateOpts.repo, localID, opts)
		if err != nil {
			return err
		}
		if !result.Result {
			return fmt.Errorf("更新 PR 失败")
		}

		if prUpdateOpts.outputJSON {
			return printJSON(result)
		}

		fmt.Printf("✓ PR !%d 已更新\n", localID)
		fmt.Printf("  代码库: %s\n", prUpdateOpts.repo)
		if titleChanged {
			fmt.Printf("  标题:   %s\n", prUpdateOpts.title)
		}
		if descriptionChanged && prUpdateOpts.description != "" {
			fmt.Println("  描述:   已更新")
		}
		return nil
	},
}

type prActionOptions struct {
	repo       string
	outputJSON bool
}

type prLifecycleAction string

const (
	prActionClose  prLifecycleAction = "close"
	prActionReopen prLifecycleAction = "reopen"
	prActionDelete prLifecycleAction = "delete"
)

var (
	prCloseOpts  prActionOptions
	prReopenOpts prActionOptions
	prDeleteOpts prActionOptions
	prWIPOpts    prActionOptions
)

var prCloseCmd = newPRLifecycleCommand(
	"close <PR ID>",
	"关闭 PR",
	"",
	prActionClose,
	&prCloseOpts,
)

var prReopenCmd = newPRLifecycleCommand(
	"reopen <PR ID>",
	"重新打开 PR",
	"",
	prActionReopen,
	&prReopenOpts,
)

var prDeleteCmd = newPRLifecycleCommand(
	"delete <PR ID>",
	"删除 PR（Codeup 实际关闭 PR）",
	"Codeup OpenAPI 不提供 PR 硬删除；为保留可恢复能力，本命令会关闭 PR，可用 reopen 重新打开。",
	prActionDelete,
	&prDeleteOpts,
)

type prWIPResult struct {
	WIP     bool   `json:"wip"`
	Changed bool   `json:"changed"`
	Title   string `json:"title"`
}

var prWIPCmd = &cobra.Command{
	Use:     "wip <on|off> <PR ID>",
	Aliases: []string{"draft"},
	Short:   "切换 PR 的 WIP 状态",
	Long:    "Codeup 通过标题的 [wip] 前缀标记开发中状态；本命令会自动添加或移除该前缀。",
	Example: `  codeup pr wip on 15 --repo 2813489
  codeup pr wip off 15 --repo myorg/demo-repo --json`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		state := strings.ToLower(args[0])
		if state != "on" && state != "off" {
			return fmt.Errorf("WIP 状态必须是 on 或 off")
		}
		localID, err := parsePRID(args[1])
		if err != nil {
			return err
		}

		client, err := newAPIClient()
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 60*time.Second)
		defer cancel()

		mr, err := client.GetMergeRequest(ctx, prWIPOpts.repo, localID)
		if err != nil {
			return err
		}

		enabled := state == "on"
		title, changed, err := setWIPTitle(mr.Title, enabled)
		if err != nil {
			return err
		}
		if changed {
			result, err := client.UpdateMergeRequest(ctx, prWIPOpts.repo, localID, &api.UpdateMergeRequestOptions{
				Title: &title,
			})
			if err != nil {
				return err
			}
			if !result.Result {
				return fmt.Errorf("更新 PR WIP 状态失败")
			}
		}

		output := prWIPResult{WIP: enabled, Changed: changed, Title: title}
		if prWIPOpts.outputJSON {
			return printJSON(output)
		}
		if changed && enabled {
			fmt.Printf("✓ PR !%d 已标记为 WIP\n", localID)
		} else if changed {
			fmt.Printf("✓ PR !%d 已取消 WIP\n", localID)
		} else if enabled {
			fmt.Printf("PR !%d 已处于 WIP 状态\n", localID)
		} else {
			fmt.Printf("PR !%d 当前不是 WIP 状态\n", localID)
		}
		fmt.Printf("  标题: %s\n", title)
		return nil
	},
}

func newPRLifecycleCommand(use, short, long string, action prLifecycleAction, opts *prActionOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPRLifecycle(cmd, args[0], action, opts)
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&opts.repo, "repo", "r", "", "代码库 ID 或全路径（如 myorg/demo-repo）")
	flags.BoolVar(&opts.outputJSON, "json", false, "以 JSON 输出返回结果")
	_ = cmd.MarkFlagRequired("repo")
	return cmd
}

func runPRLifecycle(cmd *cobra.Command, prIDArg string, action prLifecycleAction, opts *prActionOptions) error {
	localID, err := parsePRID(prIDArg)
	if err != nil {
		return err
	}

	client, err := newAPIClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), 60*time.Second)
	defer cancel()

	var result *api.MergeRequestActionResult
	switch action {
	case prActionClose, prActionDelete:
		result, err = client.CloseMergeRequest(ctx, opts.repo, localID)
	case prActionReopen:
		result, err = client.ReopenMergeRequest(ctx, opts.repo, localID)
	default:
		return fmt.Errorf("未知的 PR 操作: %s", action)
	}
	if err != nil {
		return err
	}
	if !result.Result {
		return fmt.Errorf("%s PR 失败", action.label())
	}

	if opts.outputJSON {
		if action == prActionDelete {
			return printJSON(map[string]any{
				"result":     result.Result,
				"action":     "close",
				"hardDelete": false,
			})
		}
		return printJSON(result)
	}

	switch action {
	case prActionClose:
		fmt.Printf("✓ PR !%d 已关闭\n", localID)
	case prActionReopen:
		fmt.Printf("✓ PR !%d 已重新打开\n", localID)
	case prActionDelete:
		fmt.Printf("✓ PR !%d 已删除（Codeup 不支持硬删除，已关闭，可 reopen）\n", localID)
	}
	return nil
}

func parsePRID(value string) (int64, error) {
	localID, err := strconv.ParseInt(value, 10, 64)
	if err != nil || localID <= 0 {
		return 0, fmt.Errorf("PR ID 必须是正整数")
	}
	return localID, nil
}

func setWIPTitle(title string, enabled bool) (string, bool, error) {
	const marker = "[wip]"
	hasWIP := len(title) >= len(marker) && strings.EqualFold(title[:len(marker)], marker)
	if enabled {
		if hasWIP {
			return title, false, nil
		}
		if strings.TrimSpace(title) == "" {
			return "", false, fmt.Errorf("PR 标题为空，无法设置 WIP")
		}
		return marker + " " + title, true, nil
	}
	if !hasWIP {
		return title, false, nil
	}

	trimmed := strings.TrimLeft(title[len(marker):], " \t")
	if strings.TrimSpace(trimmed) == "" {
		return "", false, fmt.Errorf("PR 标题仅包含 WIP 标记，无法取消 WIP")
	}
	return trimmed, true, nil
}

func (a prLifecycleAction) label() string {
	switch a {
	case prActionClose:
		return "关闭"
	case prActionReopen:
		return "重新打开"
	case prActionDelete:
		return "删除"
	default:
		return string(a)
	}
}

func init() {
	listFlags := prListCmd.Flags()
	listFlags.StringSliceVarP(&prListOpts.repos, "repo", "r", nil, "代码库 ID 或全路径（可重复或逗号分隔）")
	listFlags.StringVar(&prListOpts.state, "state", "", "状态：opened、merged、closed")
	listFlags.StringVarP(&prListOpts.search, "search", "s", "", "按标题搜索")
	listFlags.StringSliceVar(&prListOpts.authors, "author", nil, "创建者用户 ID（可重复或逗号分隔）")
	listFlags.StringSliceVar(&prListOpts.reviewers, "reviewer", nil, "评审人用户 ID（可重复或逗号分隔）")
	listFlags.IntVar(&prListOpts.page, "page", 1, "页码")
	listFlags.IntVar(&prListOpts.perPage, "per-page", 20, "每页数量（最大 100）")
	listFlags.BoolVar(&prListOpts.outputJSON, "json", false, "以 JSON 输出完整返回结果")

	f := prCreateCmd.Flags()
	f.StringVarP(&prCreateOpts.repo, "repo", "r", "", "代码库 ID 或全路径（如 myorg/demo-repo）")
	f.StringVarP(&prCreateOpts.title, "title", "t", "", "标题（必填，不超过 256 字符）")
	f.StringVarP(&prCreateOpts.description, "description", "d", "", "描述（不超过 10000 字符）")
	f.StringVarP(&prCreateOpts.sourceBranch, "source", "s", "", "源分支（必填）")
	f.StringVar(&prCreateOpts.targetBranch, "target", "", "目标分支（必填）")
	f.Int64Var(&prCreateOpts.sourceProjectID, "source-project-id", 0, "源库 ID（--repo 为数字时默认取其值）")
	f.Int64Var(&prCreateOpts.targetProjectID, "target-project-id", 0, "目标库 ID（--repo 为数字时默认取其值）")
	f.StringSliceVar(&prCreateOpts.reviewers, "reviewer", nil, "评审人用户 ID（可重复或逗号分隔）")
	f.StringVar(&prCreateOpts.workItemIDs, "work-items", "", "关联工作项 ID 列表（逗号分隔）")
	f.BoolVar(&prCreateOpts.aiReview, "ai-review", false, "触发 AI 评审")
	f.BoolVar(&prCreateOpts.outputJSON, "json", false, "以 JSON 输出完整返回结果")

	_ = prCreateCmd.MarkFlagRequired("repo")
	_ = prCreateCmd.MarkFlagRequired("title")
	_ = prCreateCmd.MarkFlagRequired("source")
	_ = prCreateCmd.MarkFlagRequired("target")

	updateFlags := prUpdateCmd.Flags()
	updateFlags.StringVarP(&prUpdateOpts.repo, "repo", "r", "", "代码库 ID 或全路径（如 myorg/demo-repo）")
	updateFlags.StringVarP(&prUpdateOpts.title, "title", "t", "", "新标题")
	updateFlags.StringVarP(&prUpdateOpts.description, "description", "d", "", "新描述；传空字符串可清空")
	updateFlags.BoolVar(&prUpdateOpts.outputJSON, "json", false, "以 JSON 输出返回结果")
	_ = prUpdateCmd.MarkFlagRequired("repo")

	wipFlags := prWIPCmd.Flags()
	wipFlags.StringVarP(&prWIPOpts.repo, "repo", "r", "", "代码库 ID 或全路径（如 myorg/demo-repo）")
	wipFlags.BoolVar(&prWIPOpts.outputJSON, "json", false, "以 JSON 输出返回结果")
	_ = prWIPCmd.MarkFlagRequired("repo")

	prCmd.AddCommand(prListCmd, prCreateCmd, prUpdateCmd, prCloseCmd, prReopenCmd, prDeleteCmd, prWIPCmd)
	rootCmd.AddCommand(prCmd)
}
