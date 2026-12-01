package main

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/identicalaffiliation/aps-variant3/app/internal/domain"
)

func printSnapshot(out io.Writer, step domain.StepSnapshot) {
	fmt.Fprintf(out, "\nМодельное время: %.4f\n", step.Time)
	for _, action := range step.Actions {
		fmt.Fprintf(out, "  %s\n", action)
	}

	fmt.Fprintln(out, "Календарь:")
	if len(step.Calendar) == 0 {
		fmt.Fprintln(out, "  пуст")
	}
	nextArrivals := make(map[int]float64)
	for _, event := range step.Calendar {
		if event.Status == domain.Generation {
			fmt.Fprintf(out, "  %.4f  GENERATION  И%d\n", event.At, event.SourceID)
			nextArrivals[event.SourceID] = event.At
		} else {
			fmt.Fprintf(out, "  %.4f  SERVICE_END П%d\n", event.At, event.DeviceID)
		}
	}

	fmt.Fprintf(out, "Буфер (УП=%d, УВ=%d):", step.PutPointer, step.TakePointer)
	for i, request := range step.Buffer {
		if request == "" {
			request = "—"
		}
		fmt.Fprintf(out, " [%d: %s]", i+1, request)
	}
	fmt.Fprintln(out)

	fmt.Fprintln(out, "Приборы:")
	for _, device := range step.Devices {
		if device.Request == "" {
			fmt.Fprintf(out, "  П%d свободен\n", device.ID)
		} else {
			fmt.Fprintf(out, "  П%d обслуживает %s до %.4f\n", device.ID, device.Request, device.EndAt)
		}
	}

	fmt.Fprintln(out, "Источники:")
	for _, source := range step.Sources {
		fmt.Fprintf(out, "  И%d: сгенерировано %d, отказов %d (%.2f%%)",
			source.SourceID, source.Generated, source.Rejected, 100*source.RejectProbability)
		if next, ok := nextArrivals[source.SourceID]; ok {
			fmt.Fprintf(out, ", следующее поступление в %.4f\n", next)
		} else {
			fmt.Fprintln(out, ", поступления завершены")
		}
	}
	fmt.Fprintf(out, "Всего: сгенерировано %d, отказов %d (%.2f%%)\n",
		step.Total.Generated, step.Total.Rejected, 100*step.Total.RejectProbability)
}

func printResults(out io.Writer, result domain.ResultsTable) {
	fmt.Fprintf(out, "\nОР1. Сводная таблица за %.4f ед. модельного времени\n", result.Time)
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Источник\tПоступило\tОтказано\tОбслужено\tPотк, %\tТпреб\tТожид\tТобсл\tДожид\tДобсл")
	for _, source := range result.Sources {
		printSourceRow(table, fmt.Sprintf("И%d", source.SourceID), source)
	}
	printSourceRow(table, "Всего", result.Total)
	fmt.Fprintln(table, "\nПрибор\tЗагрузка, %")
	for _, device := range result.Devices {
		fmt.Fprintf(table, "П%d\t%.2f\n", device.DeviceID, 100*device.Utilization)
	}
	table.Flush()
}

func printSourceRow(out io.Writer, label string, row domain.SourceStats) {
	fmt.Fprintf(out, "%s\t%d\t%d\t%d\t%.2f\t%.4f\t%.4f\t%.4f\t%.4f\t%.4f\n",
		label, row.Generated, row.Rejected, row.Served, 100*row.RejectProbability,
		row.AvgTimeInSystem, row.AvgTimeInBuffer, row.AvgServiceTime,
		row.VarTimeInBuffer, row.VarServiceTime)
}
