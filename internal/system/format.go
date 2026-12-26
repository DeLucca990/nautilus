package system

import "fmt"

// CompactBytes is `df -h` style: 916G, 4.0G, 511M. Binary units, one decimal
// below 10 and none above.
func CompactBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%dB", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	v := float64(b) / float64(div)
	if v < 10 {
		return fmt.Sprintf("%.1f%c", v, "KMGTPE"[exp])
	}
	return fmt.Sprintf("%.0f%c", v, "KMGTPE"[exp])
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
