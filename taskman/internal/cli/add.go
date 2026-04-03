package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// AddCommand 创建添加任务的命令
func AddCommand() *cobra.Command {
	var priority string

	cmd := &cobra.Command{
		Use:   "add [description]",
		Short: "Add a new task",
		Long:  "Add a new task with description and optional priority (high, medium, low)",
		Example: `  # Add a task with medium priority
  taskman add "Buy groceries"

  # Add a task with high priority
  taskman add --priority high "Finish project deadline"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			description := strings.Join(args, " ")

			// 验证优先级
			validPriorities := map[string]bool{"high": true, "medium": true, "low": true}
			if !validPriorities[priority] {
				return fmt.Errorf("invalid priority '%s'. Use: high, medium, or low", priority)
			}

			tm := getTaskManager(cmd)
			if err := tm.Load(); err != nil {
				return fmt.Errorf("failed to load tasks: %w", err)
			}

			newTask, err := tm.AddTask(description, priority)
			if err != nil {
				return fmt.Errorf("failed to add task: %w", err)
			}

			if err := tm.Save(); err != nil {
				return fmt.Errorf("failed to save tasks: %w", err)
			}

			fmt.Printf("Added task #%d: %s [%s]\n", newTask.ID, newTask.Description, newTask.Priority)
			return nil
		},
	}

	cmd.Flags().StringVarP(&priority, "priority", "p", "medium", "task priority (high, medium, low)")
	return cmd
}
