package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const usage = `Лабораторная № 4. Многопоточность на Go

Команды:
  race [-workers 4] [-symbols 500] [-seed 42]
  scholarship [-file testdata/students.txt]
  philosophers [-rounds 3] [-quiet]

Без -file данные о студентах читаются из стандартного ввода.
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out, diagnostics io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, usage)
		return nil
	}

	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	parse := func() error {
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return fmt.Errorf("лишние параметры: %v", flags.Args())
		}
		return nil
	}

	var err error
	switch args[0] {
	case "race":
		workers := flags.Int("workers", 4, "число горутин")
		symbols := flags.Int("symbols", 500, "число символов на горутину")
		seed := flags.Int64("seed", 42, "начальное значение генератора")
		if err = parse(); err == nil {
			err = runRace(out, *workers, *symbols, *seed)
		}
	case "scholarship":
		file := flags.String("file", "", "входной файл")
		if err = parse(); err == nil {
			if *file != "" {
				var opened *os.File
				opened, err = os.Open(*file)
				if err != nil {
					return err
				}
				defer opened.Close()
				in = opened
			}
			err = runScholarship(in, out)
		}
	case "philosophers":
		rounds := flags.Int("rounds", 3, "приёмов пищи на философа")
		quiet := flags.Bool("quiet", false, "вывести только итог")
		if err = parse(); err == nil {
			err = runPhilosophers(out, *rounds, *quiet)
		}
	default:
		err = fmt.Errorf("неизвестная команда %q. Доступные команды: help", args[0])
	}
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func milliseconds(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
