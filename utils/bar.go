package utils

import (
	"fmt"
	"strings"
)

func UtilizationBar(percentage float64) string {
	const barWidth = 30

	if percentage < 0 {
		percentage = 0
	}

	if percentage > 100 {
		percentage = 100
	}

	filled := int(percentage * barWidth / 100)
	empty := barWidth - filled

	bar := strings.Repeat("█", filled) +
		strings.Repeat("░", empty)

	return fmt.Sprintf("[%s] %.2f%%", bar, percentage)
}
