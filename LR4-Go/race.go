package main

import (
	"fmt"
	"io"
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type semaphoreLock chan struct{}

func (s semaphoreLock) Lock()   { s <- struct{}{} }
func (s semaphoreLock) Unlock() { <-s }

type spinLock struct {
	busy atomic.Bool
}

func (s *spinLock) Lock() {
	for !s.busy.CompareAndSwap(false, true) {
		runtime.Gosched()
	}
}

func (s *spinLock) Unlock() { s.busy.Store(false) }

// barrier is reusable. generation identifies the phase a waiter belongs to.
type barrier struct {
	cond       *sync.Cond
	parties    int
	arrived    int
	generation uint64
}

func newBarrier(parties int) *barrier {
	return &barrier{cond: sync.NewCond(&sync.Mutex{}), parties: parties}
}

func (b *barrier) wait() {
	b.cond.L.Lock()
	defer b.cond.L.Unlock()

	generation := b.generation
	b.arrived++
	if b.arrived == b.parties {
		b.arrived = 0
		b.generation++
		b.cond.Broadcast()
		return
	}
	for generation == b.generation {
		b.cond.Wait()
	}
}

type monitor struct {
	ready *sync.Cond
	queue []byte
	head  int
}

func newMonitor(size int) *monitor {
	return &monitor{
		ready: sync.NewCond(&sync.Mutex{}),
		queue: make([]byte, 0, size),
	}
}

func (m *monitor) push(symbol byte) {
	m.ready.L.Lock()
	m.queue = append(m.queue, symbol)
	m.ready.Signal()
	m.ready.L.Unlock()
}

func (m *monitor) pop() byte {
	m.ready.L.Lock()
	defer m.ready.L.Unlock()

	for m.head == len(m.queue) {
		m.ready.Wait()
	}
	symbol := m.queue[m.head]
	m.head++
	return symbol
}

type record struct {
	worker int
	symbol byte
}

type raceResult struct {
	winner   int
	duration time.Duration
	records  []record
}

func randomASCII(workers, symbols int, seed int64) [][]byte {
	generator := rand.New(rand.NewSource(seed))
	data := make([][]byte, workers)
	for worker := range data {
		data[worker] = make([]byte, symbols)
		for index := range data[worker] {
			data[worker][index] = byte(33 + generator.Intn(94))
		}
	}
	return data
}

func race(data [][]byte, lock sync.Locker) raceResult {
	records := make([]record, 0, len(data)*len(data[0]))
	finished := make([]time.Time, len(data))
	start := newBarrier(len(data) + 1)
	var group sync.WaitGroup

	for worker, symbols := range data {
		group.Add(1)
		go func(worker int, symbols []byte) {
			defer group.Done()
			start.wait()
			for _, symbol := range symbols {
				lock.Lock()
				records = append(records, record{worker: worker, symbol: symbol})
				lock.Unlock()
			}
			finished[worker] = time.Now()
		}(worker, symbols)
	}

	begin := time.Now()
	start.wait()
	group.Wait()

	winner := 0
	last := finished[0]
	for worker, finish := range finished {
		if finish.Before(finished[winner]) {
			winner = worker
		}
		if finish.After(last) {
			last = finish
		}
	}
	return raceResult{winner: winner + 1, duration: last.Sub(begin), records: records}
}

func checkRace(data [][]byte, records []record) bool {
	positions := make([]int, len(data))
	for _, entry := range records {
		if entry.worker < 0 || entry.worker >= len(data) {
			return false
		}
		position := positions[entry.worker]
		if position >= len(data[entry.worker]) || data[entry.worker][position] != entry.symbol {
			return false
		}
		positions[entry.worker]++
	}
	for worker, symbols := range data {
		if positions[worker] != len(symbols) {
			return false
		}
	}
	return true
}

func barrierTrial(workers, phases int) time.Duration {
	start := newBarrier(workers + 1)
	phase := newBarrier(workers)
	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			start.wait()
			for i := 0; i < phases; i++ {
				phase.wait()
			}
		}()
	}

	begin := time.Now()
	start.wait()
	group.Wait()
	return time.Since(begin)
}

func spinWaitTrial(rounds int) time.Duration {
	var published, acknowledged atomic.Int64
	done := make(chan struct{})
	start := make(chan struct{})
	go func() {
		defer close(done)
		<-start
		for i := 1; i <= rounds; i++ {
			for published.Load() != int64(i) {
				runtime.Gosched()
			}
			acknowledged.Store(int64(i))
		}
	}()

	begin := time.Now()
	close(start)
	for i := 1; i <= rounds; i++ {
		published.Store(int64(i))
		for acknowledged.Load() != int64(i) {
			runtime.Gosched()
		}
	}
	<-done
	return time.Since(begin)
}

func monitorTrial(symbols []byte) (time.Duration, []byte) {
	queue := newMonitor(len(symbols))
	result := make([]byte, len(symbols))
	start := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-start
		for i := range result {
			result[i] = queue.pop()
		}
	}()

	begin := time.Now()
	close(start)
	for _, symbol := range symbols {
		queue.push(symbol)
	}
	<-done
	return time.Since(begin), result
}

func raceLocks() []struct {
	name string
	lock sync.Locker
} {
	return []struct {
		name string
		lock sync.Locker
	}{
		{"Mutex", &sync.Mutex{}},
		{"Semaphore", make(semaphoreLock, 1)},
		{"SpinLock", &spinLock{}},
	}
}

func runRace(out io.Writer, workers, symbols int, seed int64) error {
	if workers < 1 || workers > 64 || symbols < 1 || symbols > 100000 {
		return fmt.Errorf("workers должен быть от 1 до 64, symbols — от 1 до 100000")
	}
	if workers*symbols > 1000000 {
		return fmt.Errorf("за один запуск допускается не более 1000000 записей")
	}

	data := randomASCII(workers, symbols, seed)
	fmt.Fprintf(out, "Гонка: %d горутин, %d символов на каждую, seed=%d\n", workers, symbols, seed)
	for _, trial := range raceLocks() {
		result := race(data, trial.lock)
		if !checkRace(data, result.records) {
			return fmt.Errorf("%s: содержимое общего буфера не совпадает с исходными данными", trial.name)
		}

		var rate float64
		if result.duration > 0 {
			rate = float64(len(result.records)) / result.duration.Seconds()
		}
		fmt.Fprintf(out, "%-10s %10.4f мс | %12.0f символов/с | победитель %d | записей %d | OK\n",
			trial.name, milliseconds(result.duration), rate, result.winner, len(result.records))

		if len(result.records) <= 40 {
			for _, entry := range result.records {
				fmt.Fprintf(out, "[%d:%c] ", entry.worker+1, entry.symbol)
			}
			fmt.Fprintln(out)
		}
	}

	fmt.Fprintln(out, "\nОтдельные операции синхронизации")
	fmt.Fprintf(out, "Barrier    %10.4f мс | %d фаз, %d горутин\n",
		milliseconds(barrierTrial(workers, symbols)), symbols, workers)
	fmt.Fprintf(out, "SpinWait   %10.4f мс | %d обменов сигналом, 2 горутины\n",
		milliseconds(spinWaitTrial(symbols)), symbols)
	duration, copied := monitorTrial(data[0])
	if string(copied) != string(data[0]) {
		return fmt.Errorf("Monitor: порядок или состав символов изменился")
	}
	fmt.Fprintf(out, "Monitor    %10.4f мс | %d переданных символов, 2 горутины | OK\n",
		milliseconds(duration), symbols)
	return nil
}
