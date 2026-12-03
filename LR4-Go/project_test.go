package main

import (
	"bytes"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestRace(t *testing.T) {
	for _, workers := range []int{1, 4} {
		data := randomASCII(workers, 50, 42)
		for _, trial := range raceLocks() {
			t.Run(trial.name, func(t *testing.T) {
				result := race(data, trial.lock)
				if result.winner < 1 || result.winner > workers {
					t.Fatalf("winner outside 1..%d: %d", workers, result.winner)
				}
				if !checkRace(data, result.records) ||
					checkRace(data, result.records[:len(result.records)-1]) {
					t.Fatal("race data check produced the wrong result")
				}
			})
		}
	}
}

func TestScholarship(t *testing.T) {
	file, err := os.Open("testdata/students.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	input, err := readScholarshipInput(file)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{0, 4}
	for _, workers := range []int{1, 3, 10} {
		got := scholarshipParallel(input.students, workers, input.group, input.semester)
		if !slices.Equal(got, want) {
			t.Fatalf("%d workers: got %v, want %v", workers, got, want)
		}
	}
	if got := scholarshipParallel(input.students, 3, 999, input.semester); len(got) != 0 {
		t.Fatalf("nonexistent group: got %v", got)
	}
	if got := scholarshipParallel(nil, 3, 101, 2); len(got) != 0 {
		t.Fatalf("empty input: got %v", got)
	}
	if _, err := readScholarshipInput(strings.NewReader("1 2 101 2\nИванов\n101 1\n2 6 Математика\n")); err == nil {
		t.Fatal("invalid grade accepted")
	}
}

func TestPhilosophers(t *testing.T) {
	const rounds = 10
	result := dine(rounds, true)
	if result.overlap {
		t.Fatal("adjacent philosophers ate simultaneously")
	}
	if len(result.events) != 2*philosopherCount*rounds {
		t.Fatalf("unexpected number of dining events: %d", len(result.events))
	}

	var eating [philosopherCount]bool
	for _, event := range result.events {
		id := event.philosopher
		next := (id + 1) % philosopherCount
		previous := (id + philosopherCount - 1) % philosopherCount
		if event.starting && (eating[next] || eating[previous]) {
			t.Fatalf("adjacent dining recorded in log: philosopher %d", id+1)
		}
		if event.starting == eating[id] {
			t.Fatalf("unexpected event order for philosopher %d", id+1)
		}
		eating[id] = event.starting
	}

	for id, meals := range result.meals {
		if meals != rounds || eating[id] {
			t.Fatalf("philosopher %d: %d finished meals, want %d", id+1, meals, rounds)
		}
	}
}

func TestCLI(t *testing.T) {
	cases := []struct {
		args     []string
		contains []string
	}{
		{[]string{"race", "-workers", "4", "-symbols", "5"}, []string{
			"записей 20 | OK", "победитель", "символов/с", "Mutex", "Semaphore",
			"SpinLock", "Barrier", "SpinWait", "Monitor",
		}},
		{[]string{"scholarship", "-file", "testdata/students.txt"}, []string{
			"Последовательно:", "Параллельно:", "Количество получателей: 2",
			"Иванова Анна Сергеевна получает стипендию", "Орлова Мария Денисовна получает стипендию",
		}},
		{[]string{"philosophers", "-quiet"}, []string{
			"Философ 1: 3 приёмов пищи", "Философ 5: 3 приёмов пищи", "Проверка соседей: OK",
		}},
	}
	for _, test := range cases {
		t.Run(test.args[0], func(t *testing.T) {
			var out bytes.Buffer
			if err := run(test.args, strings.NewReader(""), &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			for _, expected := range test.contains {
				if !strings.Contains(out.String(), expected) {
					t.Fatalf("output missing %q:\n%s", expected, &out)
				}
			}
		})
	}
}

func BenchmarkSynchronization(b *testing.B) {
	const workers, symbols = 4, 500
	data := randomASCII(workers, symbols, 42)
	for _, trial := range raceLocks() {
		b.Run(trial.name, func(b *testing.B) {
			b.ReportMetric(float64(workers*symbols), "symbols/op")
			for i := 0; i < b.N; i++ {
				race(data, trial.lock)
			}
		})
	}
	b.Run("Barrier", func(b *testing.B) {
		b.ReportMetric(symbols, "phases/op")
		for i := 0; i < b.N; i++ {
			barrierTrial(workers, symbols)
		}
	})
	b.Run("SpinWait", func(b *testing.B) {
		b.ReportMetric(symbols, "exchanges/op")
		for i := 0; i < b.N; i++ {
			spinWaitTrial(symbols)
		}
	})
	b.Run("Monitor", func(b *testing.B) {
		b.ReportMetric(symbols, "symbols/op")
		for i := 0; i < b.N; i++ {
			monitorTrial(data[0])
		}
	})
}
