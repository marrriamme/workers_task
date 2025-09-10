package repository

import (
	"queue-worker/internal/models"
	"queue-worker/internal/models/errs"
	"sync"
	"time"
)

type TaskRepository interface {
	Create(task *models.Task) error
	Update(task *models.Task) error
	GetByID(id string) (*models.Task, error)
	GetAll() ([]*models.Task, error)
	Delete(id string) error
}

type InMemoryTaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*models.Task
}

func NewInMemoryTaskRepository() TaskRepository {
	return &InMemoryTaskRepository{
		tasks: make(map[string]*models.Task),
	}
}

func (r *InMemoryTaskRepository) Create(task *models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; exists {
		return errs.ErrTaskAlreadyExists
	}

	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRepository) Update(task *models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; !exists {
		return errs.ErrTaskNotFound
	}

	task.UpdatedAt = time.Now()
	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRepository) GetByID(id string) (*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, exists := r.tasks[id]
	if !exists {
		return nil, errs.ErrTaskNotFound
	}
	return task, nil
}

func (r *InMemoryTaskRepository) GetAll() ([]*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tasks := make([]*models.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		taskCopy := *task
		tasks = append(tasks, &taskCopy)
	}
	return tasks, nil
}

func (r *InMemoryTaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[id]; !exists {
		return errs.ErrTaskNotFound
	}

	delete(r.tasks, id)
	return nil
}
