package data

import (
	"errors"
	"time"

	"task_manager/models"
)

var tasks = []models.Task{
	{ID: "1", Title: "washColot", Description: "now", Status: "undone", DueDate: time.Now()},
	{ID: "2", Title: "washColot", Description: "now", Status: "undone", DueDate: time.Now().AddDate(0, 0, 1)},
	{ID: "3", Title: "washColot", Description: "now", Status: "undone", DueDate: time.Now().AddDate(0, 0, 2)},
}

func GetAllTasks() []models.Task {
	return tasks
}

func GetTaskByID(id string) (models.Task, error) {
	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Task{}, errors.New("task not found")
}

func AddTask(newTask models.Task) {
	if newTask.DueDate.IsZero() {
		newTask.DueDate = time.Now()
	}
	tasks = append(tasks, newTask)
}

func UpdateTask(id string, updated models.Task) error {
	for i, t := range tasks {
		if t.ID == id {
			if updated.Title != "" {
				tasks[i].Title = updated.Title
			}
			if updated.Description != "" {
				tasks[i].Description = updated.Description
			}
			if updated.Status != "" {
				tasks[i].Status = updated.Status
			}
			return nil
		}
	}
	return errors.New("task not found")
}

func DeleteTask(id string) error {
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("task not found")
}
