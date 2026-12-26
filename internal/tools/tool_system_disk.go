package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/DeLucca990/nautilus/internal/system"
)

func handleDiskStats(ctx context.Context, _ emptyInput) (string, error) {
	d, err := system.GetMediaDisk(ctx)
	if err != nil {
		return "", err
	}
	return renderDisk(d), nil
}

func renderDisk(d system.DiskUsage) string {
	cols := []column{
		{"Path", alignLeft},
		{"Size", alignRight},
		{"Used", alignRight},
		{"Avail", alignRight},
		{"Use%", alignRight},
		{"Inodes%", alignRight},
	}
	inodes := "-" // some filesystems, btrfs among them, have no fixed count
	if d.InodesTotal > 0 {
		inodes = fmt.Sprintf("%.0f%%", d.InodesUsedPercent)
	}

	var b strings.Builder
	b.WriteString(table(cols, [][]string{{
		d.Path,
		system.CompactBytes(d.TotalBytes),
		system.CompactBytes(d.UsedBytes),
		system.CompactBytes(d.FreeBytes),
		fmt.Sprintf("%.0f%%", d.UsedPercent),
		inodes,
	}}))
	for _, warn := range d.Warnings {
		fmt.Fprintf(&b, "\nwarning: %s\n", warn)
	}
	return b.String()
}
