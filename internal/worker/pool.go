package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/benderrr/digimart/internal/event"
)

type Task struct {
	Event event.Event
}

type Pool struct {
	workers    int
	taskQueue  chan Task
	handler    func(ctx context.Context, event event.Event) error
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	logger     *log.Logger
}

func NewPool(workers int, queueSize int, handler func(ctx context.Context, event event.Event) error, logger *log.Logger) *Pool {
	ctx, cancel := context.WithCancel(context.Background())

	return &Pool{
		workers:   workers,
		taskQueue: make(chan Task, queueSize),
		handler:   handler,
		ctx:       ctx,
		cancel:    cancel,
		logger:    logger,
	}
}

func (p *Pool) Start() {
	p.logger.Printf("starting worker pool with %d workers", p.workers)

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()

	p.logger.Printf("worker %d started", id)

	for {
		select {
		case <-p.ctx.Done():
			p.logger.Printf("worker %d stopping", id)
			return
		case task := <-p.taskQueue:
			p.logger.Printf("worker %d processing event: %s", id, task.Event.Type)

			ctx, cancel := context.WithTimeout(p.ctx, 30*time.Second)
			err := p.handler(ctx, task.Event)
			cancel()

			if err != nil {
				p.logger.Printf("worker %d error processing event: %v", id, err)
			} else {
				p.logger.Printf("worker %d completed event: %s", id, task.Event.Type)
			}
		}
	}
}

func (p *Pool) Submit(event event.Event) {
	select {
	case p.taskQueue <- Task{Event: event}:
		p.logger.Printf("event submitted to queue: %s", event.Type)
	default:
		p.logger.Printf("task queue full, dropping event: %s", event.Type)
	}
}

func (p *Pool) Stop() {
	p.logger.Println("stopping worker pool...")
	p.cancel()
	p.wg.Wait()
	p.logger.Println("worker pool stopped")
}
