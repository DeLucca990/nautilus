package system

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
)

// MediaRootEnv is the folder the media stack downloads to and serves from. Only
// the filesystem holding it is measured. Unset, there is no disk check at all.
const MediaRootEnv = "MEDIA_ROOT"

func mediaRoot() string { return strings.TrimSpace(os.Getenv(MediaRootEnv)) }

func DiskConfigured() bool { return mediaRoot() != "" }

type DiskUsage struct {
	Path string

	TotalBytes  uint64
	UsedBytes   uint64
	FreeBytes   uint64
	UsedPercent float64

	// Inodes can run out independently of space.
	InodesTotal       uint64
	InodesUsed        uint64
	InodesUsedPercent float64

	Warnings []string
}

// Above this inode percentage we warn explicitly: `df -h` hides it completely.
const inodeWarnThreshold = 80.0

const statfsTimeout = 2 * time.Second

func GetMediaDisk(ctx context.Context) (DiskUsage, error) {
	path := mediaRoot()
	if path == "" {
		return DiskUsage{}, errors.New(MediaRootEnv + " is not set")
	}

	stat, err := usageWithTimeout(ctx, path, statfsTimeout)
	if err != nil {
		return DiskUsage{}, fmt.Errorf("reading the disk at %s: %w", path, err)
	}

	u := DiskUsage{
		Path:              path,
		TotalBytes:        stat.Total,
		UsedBytes:         stat.Used,
		FreeBytes:         stat.Free,
		UsedPercent:       round2(stat.UsedPercent),
		InodesTotal:       stat.InodesTotal,
		InodesUsed:        stat.InodesUsed,
		InodesUsedPercent: round2(stat.InodesUsedPercent),
	}

	// Built here rather than in the renderer so that the overview sees it too.
	if u.InodesUsedPercent >= inodeWarnThreshold {
		u.Warnings = append(u.Warnings, fmt.Sprintf(
			"%s is at %.0f%% inode usage (%d of %d) — it can fail with "+
				`"no space left on device" even with free space`,
			u.Path, u.InodesUsedPercent, u.InodesUsed, u.InodesTotal))
	}

	return u, nil
}

// disk.Usage performs statfs, which on a network mount (NFS, SMB, SSHFS) whose
// server is down can hang for MINUTES and does not honour ctx — what is stuck
// is the kernel, not the Go code. So we abandon the wait, not the goroutine.
func usageWithTimeout(ctx context.Context, path string, timeout time.Duration) (*disk.UsageStat, error) {
	type result struct {
		stat *disk.UsageStat
		err  error
	}

	// Buffered so the abandoned goroutine can send and exit instead of
	// blocking forever on a receiver that gave up.
	ch := make(chan result, 1)

	go func() {
		stat, err := disk.UsageWithContext(ctx, path)
		ch <- result{stat, err}
	}()

	select {
	case r := <-ch:
		return r.stat, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(timeout):
		return nil, fmt.Errorf("timeout of %s (network mount unavailable?)", timeout)
	}
}
