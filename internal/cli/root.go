package cli

import (
	"fmt"
	"os"

	"github.com/claude-code-go/internal/cli/auth"
	"github.com/claude-code-go/internal/cli/config"
	"github.com/claude-code-go/internal/cli/session"
	"github.com/claude-code-go/internal/cli/version"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "claude",
	Short: "Claude Code - AI-powered coding assistant",
	Long: `Claude Code is an AI-powered coding assistant that helps you write, 
understand, and debug code. It provides intelligent code suggestions,
automated refactoring, and interactive debugging capabilities.

Examples:
  claude                    # Start interactive session
  claude "fix this bug"     # Ask Claude to fix a bug
  claude auth               # Configure authentication
  claude config set model   # Configure model settings`,
	Run: func(cmd *cobra.Command, args []string) {
		// 如果没有子命令,启动交互式会话
		if len(args) == 0 {
			session.StartInteractive()
		} else {
			// 如果有参数,作为单次查询执行
			session.ExecuteQuery(args[0])
		}
	},
}

// Execute adds all child commands to the root command and sets flags correctly.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// 全局flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.claude/config.yaml)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().Bool("json", false, "output in JSON format")
	rootCmd.PersistentFlags().Bool("no-color", false, "disable colored output")

	// 绑定viper
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("json", rootCmd.PersistentFlags().Lookup("json"))
	viper.BindPFlag("no_color", rootCmd.PersistentFlags().Lookup("no-color"))

	// 添加子命令
	rootCmd.AddCommand(auth.AuthCmd)
	rootCmd.AddCommand(config.ConfigCmd)
	rootCmd.AddCommand(version.VersionCmd)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// 使用指定的配置文件
		viper.SetConfigFile(cfgFile)
	} else {
		// 查找home目录
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// 在home目录下搜索配置文件
		viper.AddConfigPath(home + "/.claude")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.SetEnvPrefix("claude")
	viper.AutomaticEnv() // 读取环境变量

	// 如果找到配置文件,读取它
	if err := viper.ReadInConfig(); err == nil {
		if viper.GetBool("verbose") {
			fmt.Println("Using config file:", viper.ConfigFileUsed())
		}
	}
}
