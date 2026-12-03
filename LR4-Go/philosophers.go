package main

import (
	"fmt"
	"io"
	"sync"
	"time"
)

const philosopherCount = 5

type diningEvent struct {
	philosopher int
	round       int
	starting    bool
}

type diningResult struct {
	meals   [philosopherCount]int
	events  []diningEvent
	overlap bool
}

func dine(rounds int, saveEvents bool) diningResult {
	var forks [philosopherCount]sync.Mutex
	var eating [philosopherCount]bool
	var state sync.Mutex
	var result diningResult
	var group sync.WaitGroup
	start := make(chan struct{})

	for id := 0; id < philosopherCount; id++ {
		group.Add(1)
		go func(id int) {
			defer group.Done()
			left := id
			right := (id + 1) % philosopherCount
			first, second := min(left, right), max(left, right)
			previous := (id + philosopherCount - 1) % philosopherCount
			<-start

			for round := 1; round <= rounds; round++ {
				time.Sleep(time.Millisecond)
				// All philosophers acquire forks in increasing index order.
				forks[first].Lock()
				forks[second].Lock()

				state.Lock()
				if eating[previous] || eating[right] {
					result.overlap = true
				}
				eating[id] = true
				if saveEvents {
					result.events = append(result.events, diningEvent{id, round, true})
				}
				state.Unlock()

				time.Sleep(2 * time.Millisecond)

				state.Lock()
				if saveEvents {
					result.events = append(result.events, diningEvent{id, round, false})
				}
				eating[id] = false
				result.meals[id]++
				state.Unlock()

				forks[second].Unlock()
				forks[first].Unlock()
			}
		}(id)
	}

	close(start)
	group.Wait()
	return result
}

func runPhilosophers(out io.Writer, rounds int, quiet bool) error {
	if rounds < 1 || rounds > 1000 {
		return fmt.Errorf("rounds должен быть от 1 до 1000")
	}
	begin := time.Now()
	result := dine(rounds, !quiet)
	duration := time.Since(begin)
	for _, event := range result.events {
		action := "закончил"
		if event.starting {
			action = "начал"
		}
		fmt.Fprintf(out, "Философ %d %s приём пищи %d\n", event.philosopher+1, action, event.round)
	}
	for id, meals := range result.meals {
		fmt.Fprintf(out, "Философ %d: %d приёмов пищи\n", id+1, meals)
		if meals != rounds {
			return fmt.Errorf("философ %d не выполнил все циклы", id+1)
		}
	}
	if result.overlap {
		return fmt.Errorf("соседние философы ели одновременно")
	}
	fmt.Fprintf(out, "Проверка соседей: OK | время %.3f мс\n", milliseconds(duration))
	return nil
}
