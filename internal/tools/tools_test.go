package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type thingInput struct {
	Target string `json:"target"`
	Times  int    `json:"times,omitempty"`
}

// thingSet has one write over *state, which stands for whatever a service says
// an id means at the moment it is resolved.
func thingSet(ask Approver, state *string) (set *Set, writes *[]string) {
	writes = &[]string{}
	set = NewSet(ask)
	Add(set, Tool{Name: "write_thing"}, func(ctx context.Context, in thingInput) (string, error) {
		resolved := in.Target + "=" + *state
		if err := requireApproval(ctx, approval{
			message:     "Write " + resolved + "?",
			fingerprint: fingerprint("write_thing", resolved),
			refusal:     "nothing written",
			subject:     "write " + resolved,
		}); err != nil {
			return "", err
		}
		*writes = append(*writes, resolved)
		return "wrote " + resolved, nil
	})
	return set, writes
}

var writeNine = json.RawMessage(`{"target":"9"}`)

func TestApprovedWriteRunsOnce(t *testing.T) {
	state, asked := "dune", []string{}
	set, writes := thingSet(func(_ context.Context, q string) (Decision, error) {
		asked = append(asked, q)
		return Approved, nil
	}, &state)

	text, err := set.Call(context.Background(), "write_thing", writeNine)
	if err != nil || text != "wrote 9=dune" {
		t.Fatalf("got %q, %v", text, err)
	}
	if len(*writes) != 1 || len(asked) != 1 || asked[0] != "Write 9=dune?" {
		t.Fatalf("writes %v, asked %v", *writes, asked)
	}

	// An approval is for one call, not for the ones after it.
	set.Call(context.Background(), "write_thing", writeNine)
	if len(asked) != 2 {
		t.Fatalf("the second write was not asked about: %v", asked)
	}
}

func TestOnlyAnExplicitYesWrites(t *testing.T) {
	state := "dune"
	for name, ask := range map[string]Approver{
		"declined":   func(context.Context, string) (Decision, error) { return Declined, nil },
		"unanswered": func(context.Context, string) (Decision, error) { return Unanswered, nil },
		"zero value": func(context.Context, string) (Decision, error) { return "", nil },
		"failed":     func(context.Context, string) (Decision, error) { return Approved, errors.New("no chat") },
		"nobody":     nil,
	} {
		set, writes := thingSet(ask, &state)
		if text, err := set.Call(context.Background(), "write_thing", writeNine); err == nil ||
			!strings.HasPrefix(err.Error(), "nothing written: ") || len(*writes) != 0 {
			t.Errorf("%s: got %q, %v after %d writes", name, text, err, len(*writes))
		}
	}
}

func TestApprovalDoesNotCoverWhatChangedMeanwhile(t *testing.T) {
	state := "dune"
	set, writes := thingSet(func(context.Context, string) (Decision, error) {
		state = "alien" // the id now means another film
		return Approved, nil
	}, &state)

	_, err := set.Call(context.Background(), "write_thing", writeNine)
	if err == nil || !strings.Contains(err.Error(), "changed while the approval was open") || len(*writes) != 0 {
		t.Fatalf("an approval for dune wrote %v: %v", *writes, err)
	}
}

func TestArgumentsAreValidated(t *testing.T) {
	set := NewSet(nil)
	ran := 0
	Add(set, Tool{Name: "read_thing"}, func(_ context.Context, in thingInput) (string, error) {
		ran++
		return in.Target, nil
	})

	for _, bad := range []string{
		``, `null`, `{}`, `[]`, `"9"`, `{"target":9}`, `{"target":"9","times":"two"}`,
		`{"target":"9","unknown":1}`, `{"target":"9","Target":"10"}`,
	} {
		if text, err := set.Call(context.Background(), "read_thing", json.RawMessage(bad)); err == nil {
			t.Errorf("%s was accepted: %q", bad, text)
		}
	}
	if ran != 0 {
		t.Errorf("the handler ran %d times on bad arguments", ran)
	}
	if text, err := set.Call(context.Background(), "read_thing", json.RawMessage(`{"target":"9","times":2}`)); err != nil || text != "9" {
		t.Errorf("got %q, %v", text, err)
	}
	if _, err := set.Call(context.Background(), "no_such_tool", nil); err == nil {
		t.Error("an unknown tool succeeded")
	}
}

func TestEveryToolIsSound(t *testing.T) {
	for _, env := range []string{"RADARR_API_KEY", "SONARR_API_KEY", "PROWLARR_API_KEY", "JELLYFIN_API_KEY", "BAZARR_API_KEY"} {
		t.Setenv(env, "x")
	}
	t.Setenv("SERVER_URL", "http://localhost")
	t.Setenv("NAUTILUS_ALLOW_CONTAINER_NAMES", "jellyfin")

	set := New(nil)
	for i, tool := range set.Tools() {
		if tool.Description == "" {
			t.Errorf("%s has no description", tool.Name)
		}
		if i > 0 && set.Tools()[i-1].Name >= tool.Name {
			t.Errorf("%s is out of order", tool.Name)
		}
	}

	// What destroys or administers is for admins; what adds is for everyone.
	for name, everyone := range map[string]bool{
		"docker_container_exec": false, "docker_container_restart": false,
		"radarr_movie_remove": false, "sonarr_series_remove": false,
		"radarr_movie_edit": false, "sonarr_series_edit": false, "prowlarr_indexer_add": false,
		"radarr_movie_add": true, "sonarr_series_add": true,
		"nautilus_overview": true, "nautilus_resource_read": true,
	} {
		if tool := set.Tool(name); tool == nil || tool.Everyone != everyone {
			t.Errorf("%s: got %+v, want it registered with Everyone=%v", name, tool, everyone)
		}
	}
}

func TestResourceReadTakesOnlyListedDocuments(t *testing.T) {
	t.Setenv("RADARR_API_KEY", "")
	set := New(nil)

	text, err := set.Call(context.Background(), "nautilus_resource_read",
		json.RawMessage(`{"uri":"nautilus://server/configuration"}`))
	if err != nil || !strings.Contains(text, "RADARR_API_KEY") {
		t.Errorf("the configuration does not say what is missing: %v\n%s", err, text)
	}
	if _, err := set.Call(context.Background(), "nautilus_resource_read",
		json.RawMessage(`{"uri":"nautilus://radarr/quality-profiles"}`)); err == nil {
		t.Error("read a document of a service that is not configured")
	}
}

func TestProceduresFollowTheConfiguration(t *testing.T) {
	t.Setenv("SERVER_URL", "http://localhost")
	t.Setenv("RADARR_API_KEY", "")
	t.Setenv("SONARR_API_KEY", "")
	if text := Procedures(); !strings.Contains(text, "nautilus_overview") || strings.Contains(text, "has not downloaded") {
		t.Errorf("without Radarr or Sonarr: %s", text)
	}
	t.Setenv("SONARR_API_KEY", "x")
	if text := Procedures(); !strings.Contains(text, "has not downloaded") || !strings.Contains(text, "sonarr_queue_status") ||
		strings.Contains(text, "radarr_queue_status") {
		t.Errorf("with Sonarr only: %s", text)
	}
}
