package task

import (
	"encoding/json"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Task 表示一个任务
type Task struct {
	ID          int        `json:"id"`
	Description string     `json:"description"`
	Priority    string     `json:"priority"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// TaskManager 管理任务集合
type TaskManager struct {
	Tasks    []Task `json:"tasks"`
	NextID   int    `json:"next_id"`
	FilePath string `json:"-"`
}

// NewTaskManager 创建一个新的任务管理器
func NewTaskManager(filePath string) *TaskManager {
	return &TaskManager{
		Tasks:    make([]Task, 0),
		NextID:   1,
		FilePath: filePath,
	}
}

// Load 从文件加载任务
func (tm *TaskManager) Load() error {
	if data, err := os.ReadFile(tm.FilePath); err == nil {
		return json.Unmarshal(data, tm)
	}
	return nil
}

// Save 保存任务到文件
func (tm *TaskManager) Save() error {
	data, err := json.MarshalIndent(tm, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tm.FilePath, data, 0644)
}

// AddTask 添加新任务
func (tm *TaskManager) AddTask(description, priority string) (*Task, error) {
	task := Task{
		ID:          tm.NextID,
		Description: description,
		Priority:    priority,
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	tm.Tasks = append(tm.Tasks, task)
	tm.NextID++

	return &task, nil
}

// ListTasks 列出任务
func (tm *TaskManager) ListTasks(showAll bool) []Task {
	var tasks []Task
	for _, task := range tm.Tasks {
		if showAll || !task.Completed {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

// CompleteTask 标记任务为完成
func (tm *TaskManager) CompleteTask(id int) (*Task, error) {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			if tm.Tasks[i].Completed {
				return nil, nil // 任务已经完成
			}

			now := time.Now()
			tm.Tasks[i].Completed = true
			tm.Tasks[i].CompletedAt = &now

			return &tm.Tasks[i], nil
		}
	}
	return nil, nil // 任务未找到
}

// DeleteTask 删除任务
func (tm *TaskManager) DeleteTask(id int) (*Task, error) {
	for i, task := range tm.Tasks {
		if task.ID == id {
			// 从切片中移除任务
			tm.Tasks = append(tm.Tasks[:i], tm.Tasks[i+1:]...)
			return &task, nil
		}
	}
	return nil, nil // 任务未找到
}

// GetTaskFile 获取任务文件路径
func GetTaskFile() string {
	if taskFile := viper.GetString("file"); taskFile != "" {
		return taskFile
	}

	// 默认在当前目录生成 taskman.json 文件
	return "taskman.json"
}
