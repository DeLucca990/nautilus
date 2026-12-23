package tools

import (
	"context"
	"encoding/json"

	"github.com/DeLucca990/nautilus/internal/system"
)

// HOST TOOL
func handleHostInfo(ctx context.Context, _ emptyInput) (string, error) {
	info, err := system.GetHostInfo(ctx)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(info)
	return string(raw), err
}
