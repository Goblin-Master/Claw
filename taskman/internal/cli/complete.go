package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// CompleteCommand 创建标记任务完成的命令
func CompleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "complete [task-id]",
		Short: "Mark a task as completed",
		Long:  "Mark a task as completed by specifying its ID",
		Example: `  # Complete task with ID 1
  taskman complete 1`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid task ID: %s", args[0])
			}

			tm := getTaskManager(cmd)
			if err = tm.Load(); err != nil {
				return fmt.Errorf("failed to load tasks: %w", err)
			}

			completedTask, err := tm.CompleteTask(id)
			if err != nil {
				return fmt.Errorf("failed to complete task: %w", err)
			}

			if completedTask == nil {
				return fmt.Errorf("task #%d not found or already completed", id)
			}

			if err = tm.Save(); err != nil {
				return fmt.Errorf("failed to save tasks: %w", err)
			}

			fmt.Printf("Completed task #%d: %s\n", id, completedTask.Description)
			return nil
		},
	}

	return cmd
}
