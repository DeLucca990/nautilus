package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/DeLucca990/nautilus/internal/system"
)

// CPU TOOL
type coreUsageInput struct {
	SampleMS int `json:"sample_ms,omitempty" jsonschema:"sampling window in milliseconds; default 500, maximum 5000"`
}

func handleCoreUsage(ctx context.Context, in coreUsageInput) (string, error) {
	interval := time.Duration(in.SampleMS) * time.Millisecond

	cores, err := system.GetCoreUsage(ctx, interval)
	if err != nil {
		return "", err
	}

	return renderCores(cores), nil
}

func renderCores(cores []system.CoreUsage) string {
	var b strings.Builder
	for _, c := range cores {
		fmt.Fprintf(&b, "%-6s %5.1f%%  (usr %.1f  sys %.1f  io %.1f)\n",
			c.Core, c.TotalPercent,
			c.UserPercent, c.SystemPercent, c.IOWaitPercent)
	}
	return b.String()
}
