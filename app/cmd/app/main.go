package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/identicalaffiliation/aps-variant3/app/internal/domain"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("app", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	mode := flags.String("mode", "auto", "режим: auto, step или experiment")
	lambdas := flags.String("lambdas", "1.0,0.8,0.6", "интенсивности источников через запятую")
	requests := flags.Int("n", 0, "число заявок (0 — подобрать в auto, 100 в step, 10000 в experiment)")
	steps := flags.Int("steps", 0, "число шагов без клавиатуры в режиме step")
	deviceCost := flags.Float64("device-cost", 10, "стоимость прибора за единицу модельного времени")
	rejectCost := flags.Float64("reject-cost", 50, "стоимость одной потерянной тревоги")

	var cfg domain.SimulationConfig
	flags.IntVar(&cfg.DeviceCount, "devices", 3, "число приборов")
	flags.IntVar(&cfg.BufferCapacity, "buffer", 5, "число мест в буфере")
	flags.Float64Var(&cfg.ServiceMin, "a", 0.5, "минимальное время обслуживания")
	flags.Float64Var(&cfg.ServiceMax, "b", 1.5, "максимальное время обслуживания")
	flags.Int64Var(&cfg.Seed, "seed", 42, "начальное значение генератора случайных чисел")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *requests < 0 || *steps < 0 {
		return fmt.Errorf("передай параметры через флаги и используй неотрицательные значения -n и -steps")
	}
	if *steps > 0 && *mode != "step" {
		return fmt.Errorf("флаг -steps используется в режиме step")
	}

	sources, err := parseSources(*lambdas)
	if err != nil {
		return err
	}
	cfg.Sources = sources
	cfg.RequestsLimit = *requests

	switch *mode {
	case "auto":
		return runAuto(output, cfg)
	case "step":
		if cfg.RequestsLimit == 0 {
			cfg.RequestsLimit = 100
		}
		sim, err := domain.NewConfiguredSimulator(cfg)
		if err != nil {
			return err
		}
		return runStep(input, output, sim, *steps)
	case "experiment":
		if !validCost(*deviceCost) || !validCost(*rejectCost) {
			return fmt.Errorf("стоимости должны быть конечными и неотрицательными")
		}
		if cfg.RequestsLimit == 0 {
			cfg.RequestsLimit = 10_000
		}
		return runExperiment(output, cfg, *deviceCost, *rejectCost)
	default:
		return fmt.Errorf("неизвестный режим %q, допустимы auto, step и experiment", *mode)
	}
}

func parseSources(lambdas string) ([]domain.SourceConfig, error) {
	alarmTypes := []string{"неисправность оборудования", "превышение порога", "нарушение доступа"}
	objectTypes := []string{"датчик", "контроллер", "СКУД"}

	fields := strings.Split(lambdas, ",")
	sources := make([]domain.SourceConfig, len(fields))
	for i, field := range fields {
		lambda, err := strconv.ParseFloat(strings.TrimSpace(field), 64)
		if err != nil {
			return nil, fmt.Errorf("интенсивность источника И%d: %w", i+1, err)
		}
		kind := i % len(alarmTypes)
		sources[i] = domain.SourceConfig{
			Lambda: lambda, AlarmType: alarmTypes[kind],
			ObjectID: fmt.Sprintf("%s-%d", objectTypes[kind], i+1),
		}
	}
	return sources, nil
}

func runAuto(output io.Writer, cfg domain.SimulationConfig) error {
	if cfg.RequestsLimit == 0 {
		result, err := domain.Calibrate(cfg)
		if err != nil {
			return err
		}
		fmt.Fprintf(output, "Число заявок после подбора: %d\n", result.Total.Generated)
		printResults(output, result)
		return nil
	}
	sim, err := domain.NewConfiguredSimulator(cfg)
	if err != nil {
		return err
	}
	printResults(output, sim.RunAuto())
	return nil
}

func runStep(input io.Reader, output io.Writer, sim *domain.Simulator, steps int) error {
	snapshot := sim.Snapshot()
	printSnapshot(output, snapshot)
	scanner := bufio.NewScanner(input)

	for n := 0; len(snapshot.Calendar) != 0; n++ {
		if steps > 0 && n == steps {
			return nil
		}
		if steps == 0 {
			fmt.Fprint(output, "Enter — шаг, a — до конца, q — выход > ")
			if !scanner.Scan() {
				return scanner.Err()
			}
			switch strings.TrimSpace(scanner.Text()) {
			case "q":
				return nil
			case "a":
				printResults(output, sim.RunAuto())
				return nil
			case "":
			default:
				fmt.Fprintln(output, "Доступные команды: Enter, a, q.")
				continue
			}
		}
		next, ok := sim.StepWithSnapshot()
		if !ok {
			break
		}
		snapshot = next
		printSnapshot(output, snapshot)
	}
	printResults(output, sim.Results())
	return nil
}

func validCost(cost float64) bool {
	return cost >= 0 && !math.IsInf(cost, 0)
}
