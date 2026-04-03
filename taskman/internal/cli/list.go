package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// ListCommand 创建列出任务的命令
func ListCommand() *cobra.Command {
	var showAll bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all tasks",
		Long:  "List tasks with optional filtering by completion status",
		Example: `  # List pending tasks only
  taskman list

  # List all tasks including completed ones
  taskman list --all`,
		RunE: func(cmd *cobra.Command, args []string) error {
			tm := getTaskManager(cmd)
			if err := tm.Load(); err != nil {
				return fmt.Errorf("failed to load tasks: %w", err)
			}

			tasks := tm.ListTasks(showAll)
			if len(tasks) == 0 {
				fmt.Println("No tasks found.")
				return nil
			}

			fmt.Printf("%-4s %-10s %-50s %-10s %s\n", "ID", "STATUS", "DESCRIPTION", "PRIORITY", "CREATED")
			fmt.Println(strings.Repeat("-", 90))

			for _, task := range tasks {
				status := "PENDING"
				if task.Completed {
					status = "DONE"
				}

				fmt.Printf("%-4d %-10s %-50s %-10s %s\n",
					task.ID,
					status,
					truncate(task.Description, 50),
					strings.ToUpper(task.Priority),
					task.CreatedAt.Format("2006-01-02"))
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&showAll, "all", "a", false, "show completed tasks too")
	return cmd
}

// truncate 截断字符串到指定长度
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
