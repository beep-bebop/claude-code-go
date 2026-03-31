# claude-code-go

Go 实现 Claude Code CLI 工具。

## 功能

- 原生编译，启动快
- 支持流式响应
- 内置常用工具（文件读写、命令执行、搜索）
- 会话管理
- 插件系统

## 安装

需要 Go 1.21+

```bash
git clone https://github.com/beep-bebop/claude-code-go.git
cd claude-code-go
go mod download
go build -o claude ./cmd/claude
```

## 使用

### 认证

```bash
# API Key 登录
claude auth login --api-key

# 查看状态
claude auth status
```

### 交互模式

```bash
claude
```

### 单次查询

```bash
claude "解释 Go 的 goroutine"
```

## 工具

Claude 可以使用内置工具：

- `read`: 读文件
- `write`: 写文件
- `edit`: 编辑文件
- `bash`: 执行命令
- `grep`: 搜索
- `glob`: 查找文件

## 配置

配置文件在 `~/.claude/config.yaml`：

```yaml
model: deepseek-chat
base_url: https://api.deepseek.com/v1
max_tokens: 4096
temperature: 1.0
timeout: 60
auto_save: true
stream: true
```

## 项目结构

```
claude-code-go/
├── cmd/claude/        # 入口
├── internal/
│   ├── api/          # API 客户端
│   ├── agent/        # 代理协调
│   ├── cli/          # 命令
│   ├── config/       # 配置
│   ├── session/      # 会话
│   ├── tools/        # 工具
│   └── ui/           # 界面
└── pkg/              # 公共包
```

## 构建

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o bin/claude-linux ./cmd/claude

# macOS
GOOS=darwin GOARCH=amd64 go build -o bin/claude-macos ./cmd/claude

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/claude.exe ./cmd/claude
```

## 测试

```bash
go test ./...
```

## License

MIT
