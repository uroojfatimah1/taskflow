package service

import (
	"fmt"
	"task-mangement/models"
	"task-mangement/repository"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(r *repository.TaskRepository) *TaskService {
	return &TaskService{repo: r}
}

func (s *TaskService) GetTasks(userID primitive.ObjectID, status, priority string) ([]models.Task, error) {
	filter := bson.M{}

	if status != "" {
		filter["status"] = status
	}

	if priority != "" {
		filter["priority"] = priority
	}

	return s.repo.GetTasks(userID, filter)
}

func (s *TaskService) GetAllTasks(status, priority string) ([]models.Task, error) {
	filter := bson.M{}

	if status != "" {
		filter["status"] = status
	}

	if priority != "" {
		filter["priority"] = priority
	}

	tasks, err := s.repo.FindAll(filter)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *TaskService) SearchTasks(userID primitive.ObjectID, keyword string) ([]models.Task, error) {
	if keyword == "" {
		return nil, fmt.Errorf("search keyword required")
	}

	return s.repo.SearchTasks(userID, keyword)
}

func (s *TaskService) GetTaskByID(id string, userID primitive.ObjectID) (models.Task, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.Task{}, fmt.Errorf("invalid ID")
	}

	return s.repo.GetTaskByID(objID, userID)
}

func (s *TaskService) CreateTask(userID primitive.ObjectID, task models.Task) (models.Task, error) {
	task.ID = primitive.NewObjectID()
	task.UserID = userID
	task.CreatedAt = time.Now()

	// Defaults
	if task.Status == "" {
		task.Status = "pending"
	}

	if task.Priority == "" {
		task.Priority = "medium"
	}

	err := s.repo.CreateTask(task)
	if err != nil {
		return models.Task{}, err
	}

	return task, nil
}

func (s *TaskService) UpdateTask(id string, userID primitive.ObjectID, task models.Task) (models.Task, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.Task{}, fmt.Errorf("invalid ID")
	}

	update := bson.M{}

	if task.Title != "" {
		update["title"] = task.Title
	}
	if task.Description != "" {
		update["description"] = task.Description
	}
	if task.Priority != "" {
		update["priority"] = task.Priority
	}

	err = s.repo.UpdateTask(objID, userID, update)
	if err != nil {
		return models.Task{}, err
	}

	return s.repo.GetTaskByID(objID, userID)
}

func (s *TaskService) UpdateTaskStatus(id string, userID primitive.ObjectID, status string) error {
	validStatuses := map[string]bool{
		"pending":     true,
		"in_progress": true,
		"done":        true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("invalid status")
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID")
	}

	return s.repo.UpdateTaskStatus(objID, userID, status)
}

func (s *TaskService) DeleteTask(id string, userID primitive.ObjectID, isAdmin bool) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID")
	}

	filter := bson.M{"_id": objID}

	if !isAdmin {
		filter["user_id"] = userID
	}

	return s.repo.DeleteTask(filter)
}
