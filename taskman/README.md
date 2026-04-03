# taskman

taskman 是一个命令行任务管理工具，使用 Cobra 和 Viper 构建，具有模块化架构和 LLM 友好的文档生成功能。

## 功能

- 使用 Cobra 构建命令行界面
- 使用 Viper 管理配置
- 模块化项目结构（企业级架构）
- 支持任务增删改查
- 支持任务优先级设置（high, medium, low）
- 支持 LLM 友好的文档生成
- 支持配置文件、环境变量和命令行标志的配置覆盖

## 用法

### 基本命令

```bash
# 查看帮助信息
taskman --help

# 添加任务
taskman add "Buy groceries" --priority high

# 列出任务
taskman list

# 列出所有任务（包括已完成的）
taskman list --all

# 标记任务为完成
taskman complete 1

# 删除任务
taskman delete 1

# 生成 LLM 友好的文档
taskman docgen
```

### 全局标志

- `-f, --file string` - 指定任务文件路径（默认是当前目录下的 `taskman.json`）
- `-h, --help` - 显示帮助信息

### 配置优先级
taskman 使用以下优先级顺序（从高到低）：

1. 命令行标志（例如 `--file custom.json`）
2. 环境变量
3. 配置文件（`~/.taskman.yaml`）
4. 默认值

### 任务文件位置

默认情况下，taskman 会在当前目录创建 `taskman.json` 文件存储任务数据。您可以通过以下方式指定自定义位置：

```bash
# 使用命令行标志
taskman add "Task description" --file /path/to/custom.json

# 使用短标志
taskman list -f /path/to/custom.json
```

## 项目结构

```
taskman/
├── cmd/
│   └── root.go           # 根命令定义，导出 Root() 供文档生成使用
├── internal/
│   ├── cli/
│   │   ├── add.go        # add 命令实现
│   │   ├── complete.go   # complete 命令实现
│   │   ├── delete.go     # delete 命令实现
│   │   ├── list.go       # list 命令实现
│   │   ├── docgen.go     # docgen 命令实现
│   │   └── shared.go     # 共享函数和配置初始化
│   └── task/
│       └── task.go       # 核心任务管理逻辑
├── docs/
│   └── cli/              # 生成的 LLM 友好文档
├── main.go               # 主入口
├── go.mod                # Go 模块定义
├── go.sum                # 依赖项校验和
└── README.md             # 项目文档
```

## 命令详解

### add - 添加任务

添加一个新任务，支持设置优先级。

```bash
# 添加一个中等优先级的任务
taskman add "Buy groceries"

# 添加一个高优先级的任务
taskman add --priority high "Finish project deadline"

# 使用短标志
taskman add -p low "Walk the dog"
```

**选项：**
- `-p, --priority string` - 任务优先级（high, medium, low），默认 medium

### list - 列出任务

列出所有任务，默认只显示未完成的任务。

```bash
# 列出未完成的任务
taskman list

# 列出所有任务（包括已完成的）
taskman list --all

# 使用短标志
taskman list -a
```

**选项：**
- `-a, --all` - 显示所有任务，包括已完成的

### complete - 完成任务

将指定 ID 的任务标记为已完成。

```bash
# 完成任务 ID 为 1 的任务
taskman complete 1
```

### delete - 删除任务

删除指定 ID 的任务。

```bash
# 删除任务 ID 为 1 的任务
taskman delete 1
```

### docgen - 生成文档

生成 LLM 友好的 CLI 文档，支持 Markdown、Man 和 ReST 格式。

```bash
# 生成 Markdown 文档（默认）
taskman docgen

# 生成 Markdown 文档到指定目录
taskman docgen --out ./my-docs

# 生成带 YAML 前置内容的 Markdown（适合静态网站）
taskman docgen --frontmatter

# 生成 Man 页面
taskman docgen --format man --out ./man

# 生成 ReST 文档
taskman docgen --format rest --out ./rest
```

**选项：**
- `-o, --out string` - 输出目录（默认 `./docs/cli`）
- `-t, --format string` - 文档格式（markdown, man, rest），默认 markdown
- `-F, --frontmatter` - 在 Markdown 中添加 YAML 前置内容

## 示例

### 1. 基本使用流程

```bash
# 添加几个任务
taskman add "Buy groceries" --priority high
taskman add "Walk the dog" --priority medium
taskman add "Read a book" --priority low

# 查看任务列表
taskman list

# 标记第一个任务完成
taskman complete 1

# 查看所有任务（包括已完成的）
taskman list --all

# 删除第二个任务
taskman delete 2
```

### 2. 使用自定义任务文件

```bash
# 使用自定义文件路径
taskman add "Work task" --file ./work-tasks.json
taskman list --file ./work-tasks.json
```

### 3. 生成文档

```bash
# 生成 Markdown 文档
taskman docgen

# 生成的文档位于 docs/cli/ 目录
dir docs/cli
```

## 任务数据结构

任务以 JSON 格式存储，结构如下：

```json
{
  "tasks": [
    {
      "id": 1,
      "description": "Buy groceries",
      "priority": "high",
      "completed": false,
      "created_at": "2026-04-03T10:00:00Z",
      "completed_at": null
    }
  ],
  "next_id": 2
}
```

## 开发

### 添加新命令

1. 在 `internal/cli/` 目录下创建新的命令文件
2. 实现命令构造函数，返回 `*cobra.Command`
3. 在 `cmd/root.go` 中注册新命令

示例：

```go
// internal/cli/mycommand.go
package cli

import "github.com/spf13/cobra"

func MyCommand() *cobra.Command {
    return &cobra.Command{
        Use:   "mycommand",
        Short: "Short description",
        Long:  "Long description",
        RunE: func(cmd *cobra.Command, args []string) error {
            // 命令逻辑
            return nil
        },
    }
}
```

然后在 `cmd/root.go` 中添加：

```go
rootCmd.AddCommand(cli.MyCommand())
```

## 许可证

MIT
