package threadpool

import (
	"testing"
	"time"
)

type blockingTask struct {
	started  chan struct{}
	release  chan struct{}
	finished chan struct{}
}

func (task blockingTask) Run() {
	close(task.started)
	<-task.release
	close(task.finished)
}

func TestCloseWithRunningTask(t *testing.T) {
	pool := NewThreadPool(1, 1)
	task := blockingTask{make(chan struct{}), make(chan struct{}), make(chan struct{})}
	if err := pool.Execute(task); err != nil {
		t.Fatal(err)
	}
	select {
	case <-task.started:
	case <-time.After(time.Second):
		t.Fatal("task did not start")
	}
	pool.Close()
	close(task.release)
	select {
	case <-task.finished:
	case <-time.After(time.Second):
		t.Fatal("running task did not finish")
	}
	if err := pool.Execute(task); err == nil {
		t.Fatal("accepted a task after Close")
	}
	pool.Close()
}
