package containers

import (
	"os"
	"strings"
)

// AllowlistEnv holds the container names (the NAMES column of `docker ps`) the
// state-changing tools may touch. Unset registers none of them. It is the one
// layer that holds whatever anyone approves.
//
// One list covers every action: a shell inside a container can already take it
// down, so exec and restart are not separable grants.
const AllowlistEnv = "NAUTILUS_ALLOW_CONTAINER_NAMES"

// The read-only tools need no allowlist and ignore this entirely.
func ActionAllowlist() []string { return parseAllowlist(os.Getenv(AllowlistEnv)) }

func ActionsEnabled() bool { return len(ActionAllowlist()) > 0 }

func actionAllowed(name string) bool {
	for _, allowed := range ActionAllowlist() {
		if strings.EqualFold(allowed, name) {
			return true
		}
	}
	return false
}

func parseAllowlist(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if name := strings.TrimPrefix(strings.TrimSpace(part), "/"); name != "" {
			out = append(out, name)
		}
	}
	return out
}
