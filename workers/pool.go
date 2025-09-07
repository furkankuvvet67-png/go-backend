package workers

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"go-backend/models"
)

type TransactionWorkerPool struct {
	queue       chan *models.Transaction
	workers     int
	wg          sync.WaitGroup
	successes   int64
	failures    int64
	batchSize   int
	batchBuffer []*models.Transaction
	mu          sync.Mutex
}

func NewTransactionWorkerPool(workerCount, queueSize, batchSize int) *TransactionWorkerPool {
	return &TransactionWorkerPool{
		queue:     make(chan *models.Transaction, queueSize),
		workers:   workerCount,
		batchSize: batchSize,
	}
}

func (wp *TransactionWorkerPool) Start() {
	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(i) // parameter still passed for clarity
	}
}

func (wp *TransactionWorkerPool) Stop() {
	close(wp.queue)
	wp.wg.Wait()
	wp.flushBatch()
}

func (wp *TransactionWorkerPool) Submit(tx *models.Transaction) {
	wp.queue <- tx
}

// Worker function (_ int ignores the unused parameter)
func (wp *TransactionWorkerPool) worker(_ int) {
	defer wp.wg.Done()
	for tx := range wp.queue {
		if tx.Amount > 0 {
			tx.Complete()
			atomic.AddInt64(&wp.successes, 1)
		} else {
			tx.Fail()
			atomic.AddInt64(&wp.failures, 1)
		}
		wp.addToBatch(tx)
	}
}

func (wp *TransactionWorkerPool) addToBatch(tx *models.Transaction) {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	wp.batchBuffer = append(wp.batchBuffer, tx)
	if len(wp.batchBuffer) >= wp.batchSize {
		wp.processBatch()
	}
}

func (wp *TransactionWorkerPool) flushBatch() {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	if len(wp.batchBuffer) > 0 {
		wp.processBatch()
	}
}

func (wp *TransactionWorkerPool) processBatch() {
	fmt.Printf("Processing batch of %d transactions...\n", len(wp.batchBuffer))
	// Simulate batch DB insert or logging
	time.Sleep(100 * time.Millisecond)
	wp.batchBuffer = nil
}

func (wp *TransactionWorkerPool) Stats() (successes, failures int64) {
	return atomic.LoadInt64(&wp.successes), atomic.LoadInt64(&wp.failures)
}
