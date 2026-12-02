# codeup-cli

阿里云云效（Codeup）命令行工具，使用 Go 开发。当前版本支持**列出、创建、更新、WIP、关闭、重新打开和删除（映射为关闭）PR（Codeup 合并请求）**。

## 安装

### Homebrew（macOS，推荐）

```bash
brew tap lcw332/tap
brew install --cask codeup
```

安装的是 GitHub Release 上的预编译二进制，无需本地 Go 环境。

### go install（需 Go 1.24+）

```bash
go install github.com/lcw332/codeup-cli/cmd/codeup@latest
```

安装后命令名为 `codeup`（确保 `$GOPATH/bin` 在 PATH 中）。

### 使用发布包（Windows 或无 Go 环境）

从发布包中取对应平台的压缩包解压即可：

| 平台 | 包名 |
| --- | --- |
| macOS（Apple Silicon / M 系列） | `codeup-<版本>-darwin-arm64.tar.gz` |
| macOS（Intel） | `codeup-<版本>-darwin-amd64.tar.gz` |
| Windows（64 位） | `codeup-<版本>-windows-amd64.zip` |
| Linux | `codeup-<版本>-linux-amd64.tar.gz` |

**macOS**：

```bash
tar -xzf codeup-*-darwin-arm64.tar.gz
mkdir -p ~/.local/bin && mv codeup-*/codeup ~/.local/bin/
# 若从浏览器/聊天工具下载，macOS 会隔离未签名二进制，需放行一次：
xattr -d com.apple.quarantine ~/.local/bin/codeup 2>/dev/null || true
# 确保 ~/.local/bin 在 PATH 中（zsh）：
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
```

**Windows**：解压 zip，把 `codeup.exe` 放到一个固定目录（如 `C:\Tools\codeup\`），然后在「系统设置 → 环境变量」给 `Path` 追加该目录；或直接用 PowerShell：

```powershell
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";C:\Tools\codeup", "User")
```

重开终端后运行 `codeup --help` 验证。

### 从源码构建

```bash
make build     # 编译 ./codeup
make install   # 安装到 $GOPATH/bin
make release   # 在 dist/ 下生成 mac/Windows/Linux 各平台压缩包
```

## 配置

配置优先级：**命令行参数 > 环境变量 > 配置文件**（`~/.config/codeup/config.json`）。

| 配置项 | 环境变量 | 说明 |
| --- | --- | --- |
| `domain` | `CODEUP_DOMAIN` | [服务接入点](https://help.aliyun.com/zh/yunxiao/developer-reference/service-access-point-domain) |
| `token` | `CODEUP_TOKEN` | [个人访问令牌](https://help.aliyun.com/zh/yunxiao/developer-reference/obtain-personal-access-token) |
| `org-id` | `CODEUP_ORG_ID` | 组织 ID，**仅中心版需要**；留空则按 Region 版调用 |

```bash
codeup config set domain openapi-rdc.aliyuncs.com
codeup config set token pt-xxxx
codeup config set org-id 60d54f3daccf2bbd6659f3ad   # 仅中心版
codeup config get                                    # 查看当前生效配置（令牌脱敏显示）
```

## 列出 PR

```bash
# 列出指定代码库的 PR
codeup pr list --repo 2813489

# 按状态和标题筛选
codeup pr list --repo myorg/demo-repo --state opened --search login

# 按作者/评审人筛选，分页并输出 JSON
codeup pr list --author 62c795xxxb468af8     --reviewer 62c795xxxb468af9     --page 2 --per-page 50 --json
```

支持的状态为 `opened`、`merged`、`closed`。`--repo`、`--author`、`--reviewer` 可重复指定，
也可以通过逗号分隔。

## 创建 PR

```bash
# 同库分支合并（--repo 为数字 ID 时，源/目标库 ID 自动取该 ID）
codeup pr create --repo 2813489 \
    --source feat/login --target master \
    --title "支持登录" --description "实现登录功能"

# 代码库全路径形式，需显式指定源/目标库 ID
codeup pr create --repo myorg/demo-repo \
    --source-project-id 2813489 --target-project-id 2813489 \
    --source feat/login --target master --title "支持登录"

# 指定评审人、关联工作项、触发 AI 评审、JSON 输出
codeup pr create --repo 2813489 -s feat/login --target master -t "支持登录" \
    --reviewer 62c795xxxb468af8 --work-items 722200214032b6b31e6f1434ab \
    --ai-review --json
```

成功输出示例：

```
✓ PR 创建成功 !1
  标题:   支持登录
  分支:   feat/login -> master
  状态:   UNDER_REVIEW
  链接:   https://example.com/example/demo/change/1
```

## 更新 PR

```bash
# 更新标题
codeup pr update 15 --repo 2813489 --title "新的标题"

# 更新描述；--description "" 可清空描述
codeup pr update 15 --repo myorg/demo-repo --description "新的描述"

# 只改描述并输出 JSON
codeup pr update 15 --repo 2813489 --description "新的描述" --json
```

`update` 需要传入代码库下的 PR 局部 ID（即页面链接中的 `change/<localId>`），且至少指定
`--title` 或 `--description` 之一。支持 `pull-request`、`cr` 两个别名。

## WIP、关闭、重开和删除

```bash
# 开启/关闭 WIP；Codeup 使用标题的 [wip] 前缀表示 WIP
codeup pr wip on 15 --repo 2813489
codeup pr wip off 15 --repo 2813489

# 关闭和重新打开
codeup pr close 15 --repo 2813489
codeup pr reopen 15 --repo 2813489

# 删除。Codeup OpenAPI 不支持 PR 硬删除，本命令会关闭 PR，可通过 reopen 恢复
codeup pr delete 15 --repo 2813489
```

WIP 命令会先读取当前标题，再幂等地添加或移除 `[wip]` 前缀，不会重复添加。

## Agent Skills

仓库使用 `.agents/skills/` 存放项目级 Agent Skills，供支持该通用格式的编码代理按需发现和加载项目领域知识。

当前提供：

- `codeup-cli`：Codeup/云效代码库与 PR 操作、认证配置、JSON 输出，以及本项目的维护约定。

每个技能使用通用目录格式：

```text
.agents/skills/<skill-name>/
└── SKILL.md
```

`SKILL.md` 是唯一必需文件，包含 frontmatter 和技能说明。需要时可以在技能目录中添加 `scripts/`、`references/`、`assets/` 等资源；该格式不绑定特定模型或厂商。

## 项目结构

```text
.agents/skills/             项目级 Agent Skills
  codeup-cli/
    SKILL.md                Codeup CLI 使用与维护技能
cmd/codeup/main.go         入口（go install 的目标，命令名 codeup）
internal/cli/              命令定义（cobra）
  root.go                  根命令、全局参数、版本号、配置装配
  config.go                codeup config set/get
  pr.go                    codeup pr list / create / update / wip / close / reopen / delete
internal/config/           配置文件 + 环境变量加载
internal/api/              云效 OpenAPI 客户端
  client.go                HTTP 封装、中心版/Region 版路径、错误处理
  pr.go                    PR（Codeup 合并请求）接口与数据模型
```

## 开发

```bash
go test ./...
go vet ./...
```
