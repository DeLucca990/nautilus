package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DeLucca990/nautilus/internal/containers"
	"github.com/DeLucca990/nautilus/internal/tools"
)

// newFakeTools has one read, and two writes that ask first and count: write_thing
// adds and remove_thing destroys, the line the bot draws between users and admins.
func newFakeTools(a *Approvals) (set *tools.Set, writes *atomic.Int32) {
	writes = &atomic.Int32{}
	set = tools.NewSet(a.Ask)

	tools.Add(set, tools.Tool{Name: "read_thing", Everyone: true},
		func(context.Context, struct{}) (string, error) { return "all good", nil })

	type target struct {
		Target string `json:"target"`
	}
	write := func(ctx context.Context, in target) (string, error) {
		if d, err := a.Ask(ctx, "Restart "+in.Target+"?"); err != nil || d != tools.Approved {
			return "", errors.New("the user declined it")
		}
		writes.Add(1)
		return "restarted " + in.Target, nil
	}
	tools.Add(set, tools.Tool{Name: "write_thing", Everyone: true}, write)
	tools.Add(set, tools.Tool{Name: "remove_thing"}, write)
	return set, writes
}

// The bot's real tools with the bot's real approvals, for the one thing the
// fakes above cannot show: that a write's question reaches the chat.
func TestRealWriteAsksInTheChat(t *testing.T) {
	t.Setenv(containers.AllowlistEnv, "jellyfin")
	for press, want := range map[string]string{
		"n": "container not restarted: the user declined it",
		"":  "container not restarted: the user did not answer",
	} {
		approvals, tg := newApprovalHarness(press, 42, 50*time.Millisecond)
		set := tools.New(approvals.Ask)

		_, err := set.Call(withRequester(context.Background(), 1, 42, "", true),
			"docker_container_restart", json.RawMessage(`{"container":"jellyfin"}`))
		if err == nil || err.Error() != want {
			t.Errorf("press %q: got %v, want %s", press, err, want)
		}
		if len(tg.sent) != 1 || !strings.Contains(tg.sent[0], "Restart the container") {
			t.Errorf("press %q: the question did not reach the chat: %v", press, tg.sent)
		}
	}
}
