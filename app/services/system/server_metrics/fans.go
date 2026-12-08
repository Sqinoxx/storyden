package server_metrics

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Fan struct {
	Name string
	RPM  int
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

		fans = append(fans, Fan{Name: name, RPM: rpm})
	}

	slices.SortFunc(fans, func(a, b Fan) int { return cmp.Compare(a.Name, b.Name) })

	return fans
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
