package threadpool

import (
	"fmt"
	"sync"
)

var (
	ErrPoolClosed = fmt.Errorf("thread pool is closed")
	ErrQueueFull  = fmt.Errorf("queue is full, not able add the task")
)

//ThreadPool type for holding the workers and handle the job requests
type ThreadPool struct {
	queueSize   int64
	noOfWorkers int

	jobQueue    chan interface{}
	workerPool  chan chan interface{}
	closeOnce   sync.Once
	closeHandle chan bool // Channel used to stop all the workers
}

// NewThreadPool creates thread threadpool
func NewThreadPool(noOfWorkers int, queueSize int64) *ThreadPool {
	threadPool := &ThreadPool{queueSize: queueSize, noOfWorkers: noOfWorkers}
	threadPool.jobQueue = make(chan interface{}, queueSize)
	threadPool.workerPool = make(chan chan interface{}, noOfWorkers)
	threadPool.closeHandle = make(chan bool)
	threadPool.createPool()
	return threadPool
}

func (t *ThreadPool) submitTask(task interface{}) error {
	select {
	case <-t.closeHandle:
		return ErrPoolClosed
	default:
	}
	if t.queueSize == 0 {
		return ErrQueueFull
	}
	select {
	case t.jobQueue <- task:
		return nil
	default:
		return ErrQueueFull
	}
}

// Execute submits the job to available worker
func (t *ThreadPool) Execute(task Runnable) error {
	return t.submitTask(task)
}

// ExecuteFuture will submit the task to the threadpool and return the response handle
func (t *ThreadPool) ExecuteFuture(task Callable) (*Future, error) {
	// Create future and task
	handle := &Future{response: make(chan interface{})}
	futureTask := callableTask{Task: task, Handle: handle}
	err := t.submitTask(futureTask)
	if err != nil {
		return nil, err
	}
	return futureTask.Handle, nil
}

// Close signals the dispatcher and workers to stop. Running tasks can finish.
// Leave the queues open because workers and submitters may still be sending.
func (t *ThreadPool) Close() {
	t.closeOnce.Do(func() { close(t.closeHandle) })
}

// createPool creates the workers and start listening on the jobQueue
func (t *ThreadPool) createPool() {
	for i := 0; i < t.noOfWorkers; i++ {
		worker := NewWorker(t.workerPool, t.closeHandle)
		worker.Start()
	}

	go t.dispatch()

}

// dispatch listens to the jobqueue and handles the jobs to the workers
func (t *ThreadPool) dispatch() {
	for {
		var job interface{}
		select {
		case job = <-t.jobQueue:
		case <-t.closeHandle:
			return
		}

		var jobChannel chan interface{}
		select {
		case jobChannel = <-t.workerPool:
		case <-t.closeHandle:
			return
		}

		select {
		case jobChannel <- job:
		case <-t.closeHandle:
			return
		}
	}
}
