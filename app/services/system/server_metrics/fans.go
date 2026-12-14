package server_metrics

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	fanFallbackMaxRPM = 1500

	estimatedFanName   = "CPU-Lüfter (geschätzt)"
	estimatedFanMaxRPM = 5500
	estimatedFanIdleC  = 45.0
	estimatedFanFullC  = 85.0
	estimatedFanIdle   = 30.0
	estimatedFanSmooth = 0.3

	noiseIdleDB   = 29.5
	noiseFullDB   = 41.5
	noiseRoomDrop = 10.0
)

type Fan struct {
	Name    string
	RPM     int
	MaxRPM  int
	Percent float64
	NoiseDB float64
}

func sysRoot() string {
	if root := os.Getenv("HOST_SYS"); root != "" {
		return root
	}
	return "/sys"
}

func readFans(sys string) []Fan {
	inputs, _ := filepath.Glob(filepath.Join(sys, "class", "hwmon", "hwmon*", "fan*_input"))

	fans := make([]Fan, 0, len(inputs))
	for _, input := range inputs {
		rpm, ok := readInt(input)
		if !ok || rpm <= 0 || rpm > 50000 {
			continue
		}

		dir := filepath.Dir(input)
		id := strings.TrimSuffix(filepath.Base(input), "_input")

		name := readString(filepath.Join(dir, id+"_label"))
		if name == "" {
			name = strings.TrimSpace(readString(filepath.Join(dir, "name")) + " " + strings.Replace(id, "fan", "Lüfter ", 1))
		}

		fan := Fan{Name: name, RPM: rpm, Percent: -1}
		if max, ok := readInt(filepath.Join(dir, id+"_max")); ok && max > rpm {
			fan.MaxRPM = max
		}
		if pwm, ok := readInt(filepath.Join(dir, strings.Replace(id, "fan", "pwm", 1))); ok && pwm >= 0 && pwm <= 255 {
			fan.Percent = float64(pwm) / 255 * 100
		}

		fans = append(fans, fan)
	}

	slices.SortFunc(fans, func(a, b Fan) int { return cmp.Compare(a.Name, b.Name) })

	return fans
}

func scaleFans(fans []Fan, peaks map[string]int) {
	for i := range fans {
		f := &fans[i]
		peaks[f.Name] = max(peaks[f.Name], f.RPM)

		if f.MaxRPM == 0 {
			f.MaxRPM = max(peaks[f.Name], fanFallbackMaxRPM)
		}
		if f.Percent < 0 {
			f.Percent = min(100, float64(f.RPM)/float64(f.MaxRPM)*100)
		}
	}
}

func estimateFan(tempC, prevPercent float64) Fan {
	ramp := min(1, max(0, (tempC-estimatedFanIdleC)/(estimatedFanFullC-estimatedFanIdleC)))
	target := estimatedFanIdle + ramp*(100-estimatedFanIdle)

	percent := target
	if prevPercent > 0 {
		percent = prevPercent + (target-prevPercent)*estimatedFanSmooth
	}

	rpm := int(percent/100*estimatedFanMaxRPM/50+0.5) * 50

	return Fan{Name: estimatedFanName, RPM: rpm, MaxRPM: estimatedFanMaxRPM, Percent: percent, NoiseDB: estimateNoise(percent)}
}

func estimateNoise(percent float64) float64 {
	ramp := min(1, max(0, (percent-estimatedFanIdle)/(100-estimatedFanIdle)))
	return noiseIdleDB + ramp*(noiseFullDB-noiseIdleDB) - noiseRoomDrop
}

func readString(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readInt(path string) (int, bool) {
	n, err := strconv.Atoi(readString(path))
	return n, err == nil
}
