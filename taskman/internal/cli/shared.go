package cli

import (
	"taskman/internal/task"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// 初始化配置
func init() {
	setupConfig()
}

// setupConfig 设置配置
func setupConfig() {
	viper.SetConfigName("taskman")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME")
	viper.SetDefault("priority", "medium")

	// 不设置默认值，让 GetTaskFile 函数处理默认路径
	// viper.SetDefault("file", "$HOME/taskman.json")

	viper.ReadInConfig()
}

// getTaskManager 获取任务管理器实例
func getTaskManager(cmd *cobra.Command) *task.TaskManager {
	// 从命令行标志获取任务文件路径
	filePath, _ := cmd.Flags().GetString("file")
	if filePath != "" {
		// 直接使用命令行指定的文件路径
		return task.NewTaskManager(filePath)
	}

	// 使用默认文件路径
	return task.NewTaskManager(task.GetTaskFile())
}
