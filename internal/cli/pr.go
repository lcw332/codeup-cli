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
		localID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil || localID <= 0 {
			return fmt.Errorf("PR ID 必须是正整数")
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

func init() {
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

	prCmd.AddCommand(prCreateCmd, prUpdateCmd)
	rootCmd.AddCommand(prCmd)
}
