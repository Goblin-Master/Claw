package cmd

import (
	"os"

	"taskman/internal/cli"

	"github.com/spf13/cobra"
)

// rootCmd 是应用程序的根命令
var rootCmd = &cobra.Command{
	Use:   "taskman",
	Short: "A personal task manager",
	Long: `taskman is a CLI task manager that helps you organize your work.

Store tasks locally with priorities, mark them complete, and keep
track of your productivity over time.`,
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// Root 暴露根命令供文档生成工具使用
func Root() *cobra.Command {
	return rootCmd
}

// init 初始化命令
func init() {
	// 持久标志，对所有命令可用
	rootCmd.PersistentFlags().StringP("file", "f", "", "task file (default is taskman.json in current directory)")

	// 添加子命令
	rootCmd.AddCommand(
		cli.AddCommand(),
		cli.ListCommand(),
		cli.CompleteCommand(),
		cli.DeleteCommand(),
		cli.DocgenCommand(),
	)
}
