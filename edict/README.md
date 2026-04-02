# edict

edict 是一个命令行工具，演示了如何使用 Viper 和 Cobra 进行配置管理，具有配置覆盖功能。

## 功能

- 使用 Cobra 构建命令行界面
- 使用 Viper 管理配置
- 支持配置文件、环境变量和命令行标志的配置覆盖
- 提供 serve 命令作为示例
- 支持短标志 `-c` 和长标志 `--config` 指定配置文件


## 用法

### 基本命令

```bash
# 查看帮助信息
edict --help

# 启动服务器
edict serve

# 使用自定义配置文件（长标志）
edict --config path/to/config.yaml serve

# 使用自定义配置文件（短标志）
edict -c path/to/config.yaml serve
```

### 全局标志

- `-c, --config string` - 指定配置文件路径（支持短标志 `-c` 和长标志 `--config`）
- `-h, --help` - 显示帮助信息

### 配置优先级

edict 使用以下优先级顺序（从高到低）：

1. 命令行标志（例如 `--port 8080`）
2. 环境变量（例如 `EDICT_PORT=8080`）
3. 配置文件（默认为 `./config.yaml` 或 `~/.edict/config.yaml`）
4. 默认值

### 配置文件示例

创建一个 `config.yaml` 文件：

```yaml
port: 9090
host: "0.0.0.0"
```

### 环境变量

可以使用环境变量覆盖配置：

```bash
EDICT_PORT=8080 EDICT_HOST=localhost edict serve
```

### 命令行标志

可以使用命令行标志覆盖配置：

```bash
edict serve --port 8080 --host localhost
```

## 项目结构

```
edict/
├── cmd/
│   ├── root.go      # 根命令定义
│   └── serve.go     # serve 命令定义
├── main.go         # 主入口
├── go.mod          # Go 模块定义
├── go.sum          # 依赖项校验和
└── README.md       # 项目文档
```

## 配置文件位置

edict 会在以下位置搜索配置文件：

1. 当前目录
2. `~/.edict/` 目录

配置文件可以是 YAML、JSON 或 TOML 格式，默认为 YAML。

## 示例

### 1. 使用默认配置

```bash
edict serve
# 输出: Configuration initialized. No config file found, using defaults and environment variables.
# 输出: Starting server on localhost:8080
```

### 2. 使用配置文件

创建 `config.yaml`：

```yaml
port: 9090
host: "0.0.0.0"
```

```bash
edict serve
# 输出: Configuration initialized. Using config file: config.yaml
# 输出: Starting server on 0.0.0.0:9090
```

### 3. 使用环境变量覆盖

```bash
EDICT_PORT=7070 edict serve
# 输出: Configuration initialized. Using config file: config.yaml
# 输出: Starting server on 0.0.0.0:7070
```

### 4. 使用命令行标志覆盖

```bash
edict serve --port 6060 --host 127.0.0.1
# 输出: Configuration initialized. Using config file: config.yaml
# 输出: Starting server on 127.0.0.1:6060
```

### 5. 使用短标志指定配置文件

```bash
edict -c /path/to/custom/config.yaml serve
# 输出: Configuration initialized. Using config file: /path/to/custom/config.yaml
# 输出: Starting server on localhost:8080
```

## 许可证

MIT
