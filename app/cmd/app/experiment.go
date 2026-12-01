package main

import (
	"fmt"
	"io"
	"math"
	"text/tabwriter"

	"github.com/identicalaffiliation/aps-variant3/app/internal/domain"
)

func runExperiment(out io.Writer, base domain.SimulationConfig, deviceCost, rejectCost float64) error {
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Приборов\tМест в буфере\tЗаявок\tPотк, %\tТпреб\tСтоимость за ед. времени")
	bestCost := math.Inf(1)
	var best domain.SimulationConfig
	for _, extraDevices := range []int{0, 1} {
		for _, extraSlots := range []int{0, 1} {
			cfg := base
			cfg.DeviceCount += extraDevices
			cfg.BufferCapacity += extraSlots
			sim, err := domain.NewConfiguredSimulator(cfg)
			if err != nil {
				return err
			}
			result := sim.RunAuto()
			cost := float64(cfg.DeviceCount)*deviceCost + float64(result.Total.Rejected)*rejectCost/result.Time
			fmt.Fprintf(table, "%d\t%d\t%d\t%.2f\t%.4f\t%.4f\n", cfg.DeviceCount, cfg.BufferCapacity,
				result.Total.Generated, 100*result.Total.RejectProbability, result.Total.AvgTimeInSystem, cost)
			if cost < bestCost {
				bestCost, best = cost, cfg
			}
		}
	}
	if err := table.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(out, "Минимальная стоимость среди проверенных конфигураций — %.4f, приборов %d, мест в буфере %d.\n",
		bestCost, best.DeviceCount, best.BufferCapacity)
	return nil
}
