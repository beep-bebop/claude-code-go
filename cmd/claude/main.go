package main

import (
	"github.com/claude-code-go/internal/cli"
	"go.uber.org/zap"
)

func main() {
	// 初始化日志
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	// 执行CLI命令
	if err := cli.Execute(); err != nil {
		logger.Fatal("CLI execution failed", zap.Error(err))
	}
}
