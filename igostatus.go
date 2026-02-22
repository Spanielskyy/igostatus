package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
	bat "github.com/distatus/battery"
	mem "github.com/shirou/gopsutil/mem"
	cpu "github.com/shirou/gopsutil/cpu"
)

func ReLU(n int, cap int) int {
	if n < cap {
		return n
	}
	return cap
}

func GenerateBatteryBar(percent int) string {

	var result string = "["

	for i := 0; i < 5; i++ {
		if percent > 20 * i {
			result += "#"
		} else {
			result += " "
		}
	}

	result += "]"
	return result

}

func main() {

	const levels string = "⠀⠄⠤⠦⠶⠷⠿"

	for true {

		out, err := exec.Command("pamixer", "--get-volume").Output()
		volume := strings.TrimSuffix(string(out), "\n")
		var status_vol string
		if err == nil {
			status_vol = fmt.Sprintf("VOL %s%s", volume, "%")
		} else {
			status_vol = "VOL -"
		}

		cpu_status, _ := cpu.Percent(time.Duration(0.1 * float64(time.Second)), false)
		status_cpu := fmt.Sprintf("CPU %d%s", int(cpu_status[0]), "%")

		ram_status, _ := mem.VirtualMemory()
		status_ram := fmt.Sprintf("RAM %d%s", int(ram_status.UsedPercent), "%")
		// status_ram := "RAM -"

		batteries, err := bat.GetAll()
		var status_battery string
		if err != nil {
			status_battery = "BAT -"
		} else {
			status_battery = "BAT"
			for _, battery := range batteries {
				percent_battery := int(battery.Current / battery.Full) * 100
				bar_battery := GenerateBatteryBar(percent_battery)
				status_battery += fmt.Sprintf(" %d%s %s", percent_battery, "%", bar_battery)
			}
		}

		time_now := time.Now()
		status_time := strings.Replace(fmt.Sprintf("%2d:%2d:%2d", time_now.Hour(), time_now.Minute(), time_now.Second()), " ", "0", -1)
		status_date := strings.Replace(fmt.Sprintf("%2d.%2d.%4d", time_now.Day(), time_now.Month(), time_now.Year()), " ", "0", -1)

		fmt.Printf("%s %s %s %s %s %s \n", status_vol, status_cpu, status_ram, status_battery, status_date, status_time)
		time.Sleep(time.Duration(0.1 * float64(time.Second)))
	}

}