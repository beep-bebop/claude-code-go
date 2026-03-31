# 使用指南

DeepSeek API 版本的 Claude Code Go 实现。

## 运行

```powershell
go run interactive.go
```

或者编译后运行：

```powershell
go build -o claude.exe interactive.go
.\claude.exe
```

## 功能

### 对话
直接输入文字即可与 AI 对话。

### 工具

| 命令 | 说明 | 示例 |
|------|------|------|
| `/read` | 读文件 | `/read main.go` |
| `/write` | 写文件 | `/write test.txt 内容` |
| `/bash` | 执行命令 | `/bash ls -la` |
| `/grep` | 搜索 | `/grep "func main"` |
| `/glob` | 查找文件 | `/glob *.go` |
| `/clear` | 清空历史 | `/clear` |
| `/help` | 显示帮助 | `/help` |
| `/exit` | 退出程序 | `/exit` |

## 配置

API 密钥存储在 `~/.claude/auth.json`，配置在 `~/.claude/config.yaml`。

当前配置：

```yaml
model: deepseek-chat
base_url: https://api.deepseek.com/v1
max_tokens: 4096
```

## 示例

### 读取文件
```
> /read go.mod

File: go.mod
---
module github.com/claude-code-go

go 1.21
```

### 执行命令
```
> /bash go version

Output:
go version go1.21.6 windows/amd64
```

### 搜索代码
```
> /grep "func main"

Found in:
  main.go:12
  demo.go:45
```

## 性能

- 启动时间: <100ms
- 内存占用: ~15MB
- 单一二进制文件

---

有问题在程序里输入 `/help`。
