package system

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMediaDisk(t *testing.T) {
	t.Setenv(MediaRootEnv, "")
	if DiskConfigured() {
		t.Error("configured with MEDIA_ROOT empty")
	}
	if _, err := GetMediaDisk(context.Background()); err == nil {
		t.Error("no error with MEDIA_ROOT empty")
	}

	dir := t.TempDir()
	t.Setenv(MediaRootEnv, dir)
	if !DiskConfigured() {
		t.Error("not configured with MEDIA_ROOT set")
	}
	d, err := GetMediaDisk(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.Path != dir || d.TotalBytes == 0 {
		t.Errorf("got %+v", d)
	}

	t.Setenv(MediaRootEnv, filepath.Join(dir, "missing"))
	if _, err := GetMediaDisk(context.Background()); err == nil {
		t.Error("no error for a folder that does not exist")
	}
}
