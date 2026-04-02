/*
Copyright © 2026 edict authors
*/
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	// cfgFile 用于存储配置文件路径
	cfgFile string

	// rootCmd 是edict的根命令
	rootCmd = &cobra.Command{
		Use:   "edict",
		Short: "A tool for configuration management using Viper and Cobra",
		Long:  "edict is a command-line tool that demonstrates the use of Viper and Cobra for configuration management with config override capabilities.",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// 在执行命令前初始化配置
			return initializeConfig(cmd)
		},
	}
)

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Error executing command:", err)
		os.Exit(1)
	}
}

func init() {
	// 添加全局配置文件标志，支持长标志 --config 和短标志 -c
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default locations: ., $HOME/.edict/)")
}

// initializeConfig 初始化配置
func initializeConfig(cmd *cobra.Command) error {
	// 1. 设置Viper使用环境变量
	viper.SetEnvPrefix("EDICT")
	// 允许环境变量中的嵌套键（例如 `EDICT_DATABASE_HOST`）
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	viper.AutomaticEnv()

	// 2. 处理配置文件
	if cfgFile != "" {
		// 使用标志指定的配置文件
		viper.SetConfigFile(cfgFile)
	} else {
		// 在默认位置搜索配置文件
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}

		// 搜索名为 "config" 的配置文件（无扩展名）
		viper.AddConfigPath(".")
		viper.AddConfigPath(home + "/.edict")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	// 3. 读取配置文件
	// 如果找到配置文件，则读取它。我们使用健壮的错误检查
	// 忽略 "文件未找到" 错误，但在任何其他错误时返回错误
	if err := viper.ReadInConfig(); err != nil {
		// 如果配置文件不存在，那是可以接受的
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// 4. 将Cobra标志绑定到Viper
	// 这是使标志值通过Viper可用的关键步骤
	// 它绑定传入命令的完整标志集
	err := viper.BindPFlags(cmd.Flags())
	if err != nil {
		return fmt.Errorf("failed to bind flags: %w", err)
	}

	// 可选但有用的步骤，用于调试配置
	if viper.ConfigFileUsed() != "" {
		fmt.Println("Configuration initialized. Using config file:", viper.ConfigFileUsed())
	} else {
		fmt.Println("Configuration initialized. No config file found, using defaults and environment variables.")
	}

	return nil
}
