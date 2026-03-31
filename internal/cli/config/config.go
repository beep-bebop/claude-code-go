package config

import (
	"fmt"
	"os"

	"github.com/claude-code-go/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var ConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
	Long:  `Manage Claude Code configuration settings.`,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configuration settings",
	Run: func(cmd *cobra.Command, args []string) {
		settings := viper.AllSettings()
		for key, value := range settings {
			fmt.Printf("%s: %v\n", key, value)
		}
	},
}

var getCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get a configuration value",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := viper.Get(key)
		if value == nil {
			fmt.Printf("Configuration key '%s' not found\n", key)
			os.Exit(1)
		}
		fmt.Printf("%s: %v\n", key, value)
	},
}

var setCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := args[1]
		
		viper.Set(key, value)
		
		if err := viper.WriteConfig(); err != nil {
			fmt.Printf("Error saving configuration: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Set %s = %v\n", key, value)
	},
}

var unsetCmd = &cobra.Command{
	Use:   "unset [key]",
	Short: "Unset a configuration value",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		
		// 设置为nil来删除
		viper.Set(key, nil)
		
		if err := viper.WriteConfig(); err != nil {
			fmt.Printf("Error saving configuration: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Unset %s\n", key)
	},
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration file",
	Run: func(cmd *cobra.Command, args []string) {
		// 创建默认配置
		defaultConfig := map[string]interface{}{
			"model":             "claude-3-opus-20240229",
			"max_tokens":        4096,
			"temperature":       1.0,
			"timeout":           60,
			"auto_save":         true,
			"stream":            true,
			"verbose":           false,
			"max_conversations": 100,
			"history_size":      1000,
		}
		
		for key, value := range defaultConfig {
			viper.SetDefault(key, value)
		}
		
		if err := viper.SafeWriteConfig(); err != nil {
			fmt.Printf("Error creating configuration: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Configuration file created at: %s\n", viper.ConfigFileUsed())
	},
}

func init() {
	ConfigCmd.AddCommand(listCmd)
	ConfigCmd.AddCommand(getCmd)
	ConfigCmd.AddCommand(setCmd)
	ConfigCmd.AddCommand(unsetCmd)
	ConfigCmd.AddCommand(initCmd)
}
