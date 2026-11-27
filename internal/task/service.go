package task

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

// Time computes the current time based on my format
func Time() string {
	layout := "Mon Jan _2 2006 3:04:05 PM MST"
	now := time.Now()
	return now.Format(layout)
}

// getNextId gets the next task id , if there are no tasks,the next id becomes 1.
// it keeps updating the max id in the tasks until no more tasks
func getNextId(tasks []Task) int {
	maxId := 0
	for _, task := range tasks {
		if task.Id > maxId {
			maxId = task.Id
		}
	}
	return maxId + 1
}

// CreateTask creates a task with description provided
func (s *Service) CreateTask(description string) (Task, error) {
	if strings.TrimSpace(description) == "" {
		return Task{}, errors.New("task description is required")
	}
	tasks, err := s.repo.ReadTask()
	if err != nil {
		return Task{}, fmt.Errorf("failed to read tasks: %w ", err)
	}
	Id := getNextId(tasks)
	newTask := Task{
		Id:          Id,
		Description: description,
		Status:      Todo,
		CreatedAt:   Time(),
		UpdatedAt:   Time(),
	}
	tasks = append(tasks, newTask)
	if err := s.repo.WriteTask(tasks); err != nil {
		return Task{}, fmt.Errorf("Error saving task %w", err)
	}
	return newTask, nil
}

// ListTasks lists tasks by their status , if status is not provided it Lists all tasks
func (s *Service) ListTasks(status Status) ([]Task, error) {
	if status != Unknown && status != Todo && status != InProgress && status != Done {
		return []Task{}, fmt.Errorf("task Status must be either \"todo\",\"done\", or \"in progress\"")
	}
	tasks, err := s.repo.ReadTask()
	if err != nil {
		return []Task{}, fmt.Errorf("failed to read tasks %w", err)
	}
	if len(tasks) == 0 || status == Unknown {
		return tasks, nil
	}
	taskList := []Task{}
	for _, task := range tasks {
		if task.Status == status {
			taskList = append(taskList, task)
		}
	}
	return taskList, nil
}

// DeleteTask deletes a task by its id
func (s *Service) DeleteTask(Id int) error {
	if Id <= 0 {
		return errors.New("task Id must be a positive integer")
	}
	tasks, err := s.repo.ReadTask()
	if err != nil {
		return fmt.Errorf("failed to read tasks :%w", err)
	}
	for i, task := range tasks {
		if task.Id == Id {
			// Delete elements from index i up to i+1 excluding i+1
			tasks = slices.Delete(tasks, i, i+1)
			err = s.repo.WriteTask(tasks)
			if err != nil {
				return fmt.Errorf("Failed to write tasks : %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("tasks with Id %d not found", Id)
}

// UpdateTask updates a tasks description or status or both by id,
// returns the updated task and error if any encountered
func (s *Service) UpdateTask(Id int, description string, status Status) (Task, error) {
	if Id <= 0 {
		return Task{}, errors.New("Task id needs to be provided to update task")
	}
	if strings.TrimSpace(description) == "" && status == Unknown {
		return Task{}, errors.New("At least description or status must be provided to update task")
	}
	tasks, err := s.repo.ReadTask()
	if err != nil {
		return Task{}, fmt.Errorf("failed to read tasks: %w", err)
	}
	if len(tasks) == 0 {
		return Task{}, errors.New("No tasks available to update")
	}
	taskUpdated := Task{}
	found := false
	for i := range tasks {
		if tasks[i].Id == Id {
			found = true
			if strings.TrimSpace(description) != "" {
				tasks[i].Description = description
			}
			if status != Unknown {
				tasks[i].Status = status
			}
			tasks[i].UpdatedAt = Time()
			taskUpdated = tasks[i]
			break
		}
	}
	if !found {
		return Task{}, errors.New("Task not found ")
	}
	if err := s.repo.WriteTask(tasks); err != nil {
		return Task{}, fmt.Errorf("failed to write task %w", err)
	}
	return taskUpdated, nil
}
