package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// DeleteCommand 创建删除任务的命令
func DeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete [task-id]",
		Short: "Delete a task",
		Long:  "Delete a task by specifying its ID",
		Example: `  # Delete task with ID 1
  taskman delete 1`,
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

			deletedTask, err := tm.DeleteTask(id)
			if err != nil {
				return fmt.Errorf("failed to delete task: %w", err)
			}

			if deletedTask == nil {
				return fmt.Errorf("task #%d not found", id)
			}

			if err = tm.Save(); err != nil {
				return fmt.Errorf("failed to save tasks: %w", err)
			}

			fmt.Printf("Deleted task #%d: %s\n", id, deletedTask.Description)
			return nil
		},
	}

	return cmd
}
