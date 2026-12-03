package main

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Exam struct {
	Semester int
	Subject  string
	Grade    int
}

type Student struct {
	Name  string
	Group int
	Exams []Exam
}

type scholarshipInput struct {
	students []Student
	workers  int
	group    int
	semester int
}

type studentReader struct {
	scanner *bufio.Scanner
	line    int
}

func (r *studentReader) next() (string, error) {
	for r.scanner.Scan() {
		r.line++
		if line := strings.TrimSpace(r.scanner.Text()); line != "" {
			return line, nil
		}
	}
	if err := r.scanner.Err(); err != nil {
		return "", fmt.Errorf("после строки %d: %w", r.line, err)
	}
	return "", io.EOF
}

func (r *studentReader) required(label string) (string, error) {
	line, err := r.next()
	if err != nil {
		return "", fmt.Errorf("%s: %w", label, err)
	}
	return line, nil
}

func parseNumbers(fields []string, count int) ([]int, error) {
	if len(fields) != count {
		return nil, fmt.Errorf("ожидалось %d целых чисел", count)
	}
	numbers := make([]int, count)
	for i, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("%q — недопустимое целое число", field)
		}
		numbers[i] = value
	}
	return numbers, nil
}

func readScholarshipInput(in io.Reader) (scholarshipInput, error) {
	reader := studentReader{scanner: bufio.NewScanner(in)}
	reader.scanner.Buffer(make([]byte, 4096), 1024*1024)
	line, err := reader.required("заголовок N T G S")
	if err != nil {
		return scholarshipInput{}, err
	}

	values, err := parseNumbers(strings.Fields(line), 4)
	if err != nil {
		return scholarshipInput{}, fmt.Errorf("строка %d: %w", reader.line, err)
	}
	count, workers, group, semester := values[0], values[1], values[2], values[3]
	if count < 0 || count > 1000000 || workers < 1 || workers > 1024 || group < 1 || semester < 1 {
		return scholarshipInput{}, fmt.Errorf("N должен быть от 0 до 1000000, T — от 1 до 1024, G и S — положительными")
	}

	input := scholarshipInput{
		students: make([]Student, 0, count),
		workers:  workers,
		group:    group,
		semester: semester,
	}
	for i := 0; i < count; i++ {
		student, err := readStudent(&reader, i+1)
		if err != nil {
			return scholarshipInput{}, err
		}
		input.students = append(input.students, student)
	}
	if _, err := reader.next(); err == nil {
		return scholarshipInput{}, fmt.Errorf("строка %d: лишние данные после %d записей", reader.line, count)
	} else if err != io.EOF {
		return scholarshipInput{}, err
	}
	return input, nil
}

func readStudent(reader *studentReader, id int) (Student, error) {
	label := fmt.Sprintf("студент %d", id)
	name, err := reader.required(label + ", ФИО")
	if err != nil {
		return Student{}, err
	}
	line, err := reader.required(label + ", группа и число экзаменов")
	if err != nil {
		return Student{}, err
	}
	values, err := parseNumbers(strings.Fields(line), 2)
	if err != nil {
		return Student{}, fmt.Errorf("строка %d: %w", reader.line, err)
	}
	if values[0] < 1 || values[1] < 0 || values[1] > 10000 {
		return Student{}, fmt.Errorf("строка %d: группа должна быть положительной, число экзаменов — от 0 до 10000", reader.line)
	}

	student := Student{Name: name, Group: values[0]}
	for i := 0; i < values[1]; i++ {
		line, err := reader.required(label + ", экзамен")
		if err != nil {
			return Student{}, err
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			return Student{}, fmt.Errorf("строка %d: ожидались семестр, оценка и дисциплина", reader.line)
		}
		exam, err := parseNumbers(fields[:2], 2)
		if err != nil {
			return Student{}, fmt.Errorf("строка %d: %w", reader.line, err)
		}
		if exam[0] < 1 || exam[1] < 2 || exam[1] > 5 {
			return Student{}, fmt.Errorf("строка %d: семестр должен быть положительным, оценка — от 2 до 5", reader.line)
		}
		student.Exams = append(student.Exams, Exam{
			Semester: exam[0],
			Grade:    exam[1],
			Subject:  strings.Join(fields[2:], " "),
		})
	}
	return student, nil
}

func receivesScholarship(student Student, group, semester int) bool {
	if student.Group != group {
		return false
	}

	hasExam := false
	for _, exam := range student.Exams {
		if exam.Semester != semester {
			continue
		}
		if exam.Grade < 4 {
			return false
		}
		hasExam = true
	}
	return hasExam
}

func scholarshipRange(students []Student, begin, end, group, semester int) []int {
	var matches []int
	for index := begin; index < end; index++ {
		if receivesScholarship(students[index], group, semester) {
			matches = append(matches, index)
		}
	}
	return matches
}

func scholarshipParallel(students []Student, workers, group, semester int) []int {
	if len(students) == 0 {
		return nil
	}

	workers = min(workers, len(students))
	size, extra := len(students)/workers, len(students)%workers
	partials := make([][]int, workers)
	var wait sync.WaitGroup
	begin := 0
	for worker := 0; worker < workers; worker++ {
		end := begin + size
		if worker < extra {
			end++
		}
		wait.Add(1)
		go func(worker, begin, end int) {
			defer wait.Done()
			partials[worker] = scholarshipRange(students, begin, end, group, semester)
		}(worker, begin, end)
		begin = end
	}

	wait.Wait()
	var matches []int
	for _, partial := range partials {
		matches = append(matches, partial...)
	}
	return matches
}

func runScholarship(in io.Reader, out io.Writer) error {
	input, err := readScholarshipInput(in)
	if err != nil {
		return err
	}

	begin := time.Now()
	sequential := scholarshipRange(input.students, 0, len(input.students), input.group, input.semester)
	sequentialTime := time.Since(begin)

	begin = time.Now()
	parallel := scholarshipParallel(input.students, input.workers, input.group, input.semester)
	parallelTime := time.Since(begin)

	if !slices.Equal(sequential, parallel) {
		return fmt.Errorf("последовательная и параллельная версии дали разные результаты")
	}

	fmt.Fprintf(out, "Группа %d, семестр %d | студентов %d | горутин %d\n",
		input.group, input.semester, len(input.students), min(input.workers, len(input.students)))
	fmt.Fprintf(out, "Последовательно: %.6f мс\nПараллельно:     %.6f мс\n",
		milliseconds(sequentialTime), milliseconds(parallelTime))
	fmt.Fprintf(out, "Количество получателей: %d\n", len(parallel))
	for _, index := range parallel {
		fmt.Fprintf(out, "%s получает стипендию\n", input.students[index].Name)
	}
	return nil
}
