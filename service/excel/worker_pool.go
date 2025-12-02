package excel

import (
	"context"
	"runtime"
	"sync"
)

type workerPool struct {
	taskChan chan *SheetTask
	workers  []*worker
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

func NewWorkerPool(workerCount int) WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	if workerCount <= 0 {
		workerCount = runtime.NumCPU()
	}

	wp := &workerPool{
		taskChan: make(chan *SheetTask, workerCount*2),
		workers:  make([]*worker, 0, workerCount),
		ctx:      ctx,
		cancel:   cancel,
	}

	for i := 0; i < workerCount; i++ {
		w := &worker{
			id:       i + 1,
			taskChan: wp.taskChan,
			done:     make(chan struct{}),
		}
		wp.workers = append(wp.workers, w)
	}

	return wp
}

func (wp *workerPool) Start() {
	for _, w := range wp.workers {
		wp.wg.Add(1)
		go w.processTasks(wp.ctx, &wp.wg)
	}
}

func (wp *workerPool) Stop() {
	wp.cancel()
	close(wp.taskChan)
	wp.wg.Wait()
}

func (wp *workerPool) Submit(task *SheetTask) error {
	select {
	case wp.taskChan <- task:
		return nil
	case <-wp.ctx.Done():
		return wp.ctx.Err()
	}
}

type worker struct {
	id       int
	taskChan <-chan *SheetTask
	done     chan struct{}
}

func (w *worker) processTasks(ctx context.Context, wg *sync.WaitGroup) {
	defer close(w.done)
	defer wg.Done()

	for {
		select {
		case task, ok := <-w.taskChan:
			if !ok {
				return
			}
			task.Err = task.Processor.ProcessTask(task)
			close(task.Done)
		case <-ctx.Done():
			return
		}
	}
}
