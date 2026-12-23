package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/DeLucca990/nautilus/internal/containers"
)

// DOCKER RESTART TOOL
//
// Same three layers as the exec tool: allowlist, per-call human confirmation,
// and a fingerprint tying the approval to what runs.

type restartInput struct {
	Container          string `json:"container" jsonschema:"name of the container to restart; must be in the server's restart allowlist"`
	StopTimeoutSeconds int    `json:"stop_timeout_seconds,omitempty" jsonschema:"how long to let the container shut down gracefully before it is killed; default 10, maximum 120"`
}

func handleRestart(ctx context.Context, in restartInput) (string, error) {
	if in.Container == "" {
		return "", fmt.Errorf("'container' is required")
	}

	if err := requireApproval(ctx, approval{
		message: fmt.Sprintf(
			"Restart the container %q?\n\n"+
				"It will be stopped and started again. Anything it serves goes "+
				"offline for the duration, and unsaved in-flight work is lost.",
			in.Container),
		fingerprint: restartFingerprint(in),
		refusal:     "container not restarted",
		subject:     fmt.Sprintf("restart %s", in.Container),
	}); err != nil {
		return "", err
	}

	out, err := containers.Restart(ctx, in.Container, in.StopTimeoutSeconds)
	if err != nil {
		return "", err
	}

	return renderRestartResult(out), nil
}

func restartFingerprint(in restartInput) string {
	return fingerprint("docker_container_restart", in.Container)
}

func renderRestartResult(r containers.RestartResult) string {
	var b strings.Builder

	verdict := "did NOT come back"
	if r.CameBack {
		verdict = "is running again"
	}
	fmt.Fprintf(&b, "%s: %s -> %s (%s) in %dms\n",
		r.Container, r.PreviousState, r.State, verdict, r.DurationMS)

	if r.Health != "" {
		fmt.Fprintf(&b, "healthcheck: %s\n", r.Health)
	}

	for _, w := range r.Warnings {
		fmt.Fprintf(&b, "\nwarning: %s\n", w)
	}

	return b.String()
}
