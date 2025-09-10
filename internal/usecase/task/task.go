package task

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"log"
	"math"
	"queue-worker/internal/models"
	"queue-worker/internal/models/errs"
	taskRepo "queue-worker/internal/repository/task"
	"queue-worker/internal/transport/dto"
	"sync"
	"sync/atomic"
	"time"
)

const (
	MinProcessingTime = 100 * time.Millisecond
	MaxProcessingTime = 500 * time.Millisecond
	FailureRate       = 20
	JitterMax         = 1000 * time.Millisecond
	BaseBackoff       = 2.0
)

type TaskUsecase interface {
	Enqueue(ctx context.Context, req *dto.TaskRequestDTO) error
	ProcessTasks(ctx context.Context, workers int, queueSize int)
	Shutdown()
	GetTask(ctx context.Context, taskID string) (*models.Task, error)
	GetAllTasks(ctx context.Context) ([]*models.Task, error)
}

type taskUsecase struct {
	repo          taskRepo.TaskRepository
	taskQueue     chan *models.Task
	shutdown      chan struct{}
	shutdownWg    sync.WaitGroup
	queueSize     int32
	queueCapacity int
}

func NewTaskUsecase(repo taskRepo.TaskRepository) TaskUsecase {
	return &taskUsecase{
		repo:     repo,
		shutdown: make(chan struct{}),
	}
}

func (uc *taskUsecase) Enqueue(ctx context.Context, req *dto.TaskRequestDTO) error {
	select {
	case <-uc.shutdown:
		return errs.ErrServiceUnavailable
	default:
	}

	if task, _ := uc.GetTask(ctx, req.ID); task != nil {
		return errs.ErrTaskAlreadyExists
	}

	task := &models.Task{
		ID:         req.ID,
		Payload:    req.Payload,
		MaxRetries: req.MaxRetries,
		Retries:    0,
		Status:     models.StatusQueued,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := uc.repo.Create(task); err != nil {
		return err
	}

	select {
	case uc.taskQueue <- task:
		currentSize := atomic.AddInt32(&uc.queueSize, 1)
		log.Printf("task %s enqueued successfully, QUEUE SIZE: %d/%d",
			task.ID, currentSize, uc.queueCapacity)
		return nil
	case <-ctx.Done():
		return errs.ErrTimeout
	case <-uc.shutdown:
		return errs.ErrServiceUnavailable
	case <-time.After(100 * time.Millisecond):
		if err := uc.repo.Delete(req.ID); err != nil {
			return err
		}
		return errs.ErrQueueFull
	}
}

func (uc *taskUsecase) ProcessTasks(ctx context.Context, workers int, queueSize int) {
	uc.taskQueue = make(chan *models.Task, queueSize)
	uc.queueCapacity = queueSize

	for i := 0; i < workers; i++ {
		uc.shutdownWg.Add(1)
		go uc.worker(i)
	}
}

func (uc *taskUsecase) worker(id int) {
	defer uc.shutdownWg.Done()

	for {
		select {
		case task, ok := <-uc.taskQueue:
			if !ok {
				return
			}
			currentSize := atomic.AddInt32(&uc.queueSize, -1)
			log.Printf("worker %d running task %s, QUEUE SIZE: %d/%d",
				id, task.ID, currentSize, uc.queueCapacity)
			uc.processTask(task)

		case <-uc.shutdown:
			for {
				select {
				case task, ok := <-uc.taskQueue:
					if !ok {
						return
					}
					currentSize := atomic.AddInt32(&uc.queueSize, -1)
					log.Printf("worker %d running task %s, QUEUE SIZE: %d/%d",
						id, task.ID, currentSize, uc.queueCapacity)
					uc.processTask(task)
				default:
					return
				}
			}
		}
	}
}

func (uc *taskUsecase) processTask(task *models.Task) {
	task.Status = models.StatusRunning
	task.UpdatedAt = time.Now()
	uc.repo.Update(task)

	processingTime := MinProcessingTime + time.Duration(fastRand()%uint32(MaxProcessingTime-MinProcessingTime))

	time.Sleep(processingTime)

	shouldFail := fastRand()%100 < FailureRate

	if shouldFail && task.Retries < task.MaxRetries {
		task.Retries++
		task.Status = models.StatusQueued

		backoff := time.Duration(math.Pow(BaseBackoff, float64(task.Retries))) * time.Second
		jitter := time.Duration(fastRand() % uint32(JitterMax))
		task.NextRetryAt = time.Now().Add(backoff + jitter)

		uc.repo.Update(task)

		log.Printf("task %s failed, retry %d/%d", task.ID, task.Retries, task.MaxRetries)

		go func() {
			time.Sleep(backoff + jitter)
			select {
			case <-uc.shutdown:
				log.Printf("task %s retry cancelled", task.ID)
				return
			default:
				select {
				case uc.taskQueue <- task:
					currentSize := atomic.AddInt32(&uc.queueSize, 1)
					log.Printf("task %s retry enqueued, QUEUE SIZE: %d/%d",
						task.ID, currentSize, uc.queueCapacity)
				case <-uc.shutdown:
					log.Printf("task %s retry cancelled", task.ID)
				}
			}
		}()

	} else if shouldFail {
		task.Status = models.StatusFailed
		task.UpdatedAt = time.Now()
		uc.repo.Update(task)
		log.Printf("task %s failed", task.ID)
	} else {
		task.Status = models.StatusDone
		task.UpdatedAt = time.Now()
		uc.repo.Update(task)
		log.Printf("task %s done", task.ID)
	}
}

func (uc *taskUsecase) Shutdown() {
	currentSize := atomic.LoadInt32(&uc.queueSize)
	log.Printf("===================== initiating shutdown, QUEUE SIZE: %d/%d =====================",
		currentSize, uc.queueCapacity)

	close(uc.shutdown)

	close(uc.taskQueue)

	uc.shutdownWg.Wait()

	finalSize := atomic.LoadInt32(&uc.queueSize)
	log.Printf("============== FINAL QUEUE SIZE: %d/%d ==============",
		finalSize, uc.queueCapacity)
}

func (uc *taskUsecase) GetTask(ctx context.Context, taskID string) (*models.Task, error) {
	select {
	case <-uc.shutdown:
		return nil, errs.ErrServiceUnavailable
	default:
	}

	if taskID == "" {
		return nil, errs.ErrTaskValidation
	}

	task, err := uc.repo.GetByID(taskID)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *taskUsecase) GetAllTasks(ctx context.Context) ([]*models.Task, error) {
	select {
	case <-uc.shutdown:
		return nil, errs.ErrServiceUnavailable
	default:
	}

	tasks, err := uc.repo.GetAll()
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func fastRand() uint32 {
	var b [4]byte
	_, err := rand.Read(b[:])
	if err != nil {
		return 0
	}
	return binary.LittleEndian.Uint32(b[:])
}
