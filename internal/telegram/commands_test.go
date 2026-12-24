package telegram

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-telegram/bot"

	"github.com/DeLucca990/nautilus/internal/tools"
)

func TestCommandsHaveValidNames(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range append(toolCommands, otherCommands...) {
		for _, r := range c.name {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
				t.Errorf("/%s: Telegram takes lowercase letters, digits and underscores only", c.name)
			}
		}
		if seen[c.name] {
			t.Errorf("/%s is defined twice", c.name)
		}
		seen[c.name] = true
		if d := c.description; len(d) < 3 || len(d) > 256 {
			t.Errorf("/%s: Telegram takes a description of 3 to 256 characters, got %d", c.name, len(d))
		}
	}
}

// fakeBotAPI answers the Bot API methods the bot sends with, and keeps what it sent.
type fakeBotAPI struct {
	*httptest.Server

	mu   sync.Mutex
	sent []string // message texts, and "file:<name>" for documents
}

func newFakeBotAPI(t *testing.T) *fakeBotAPI {
	t.Helper()
	f := &fakeBotAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(1 << 20)
		method := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]

		if strings.HasPrefix(r.URL.Path, "/file/") {
			fmt.Fprint(w, "OggS")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch method {
		case "getFile":
			fmt.Fprint(w, `{"ok":true,"result":{"file_id":"f","file_path":"voice/file_1.oga"}}`)
		case "sendMessage", "sendDocument", "editMessageText":
			f.mu.Lock()
			if method == "sendDocument" {
				f.sent = append(f.sent, "file:"+r.FormValue("caption"))
			} else {
				f.sent = append(f.sent, r.FormValue("text"))
			}
			f.mu.Unlock()
			fmt.Fprint(w, `{"ok":true,"result":{"message_id":1,"date":0,"chat":{"id":1,"type":"private"}}}`)
		default:
			fmt.Fprint(w, `{"ok":true,"result":true}`)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeBotAPI) texts() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.sent, "\n---\n")
}

// newCommandTools has read tools that echo the container they got, and
// docker_container_restart. sonarr_queue_status is left out, as on a server
// without Sonarr.
func newCommandTools(a *Approvals) (set *tools.Set, restarts *atomic.Int32) {
	restarts = &atomic.Int32{}
	set = tools.NewSet(a.Ask)

	type args struct {
		Container string `json:"container,omitempty"`
	}
	for _, name := range []string{"docker_container_logs", "radarr_queue_status"} {
		tools.Add(set, tools.Tool{Name: name, Everyone: true}, func(_ context.Context, in args) (string, error) {
			return fmt.Sprintf("%s container=%s", name, in.Container), nil
		})
	}
	tools.Add(set, tools.Tool{Name: "docker_container_restart"}, func(_ context.Context, in args) (string, error) {
		restarts.Add(1)
		return in.Container + " is running again", nil
	})
	return set, restarts
}

func newCommandBot(t *testing.T, press string, admins ...int64) (*Bot, *fakeBotAPI, *fakeTelegram, *atomic.Int32) {
	t.Helper()
	api := newFakeBotAPI(t)
	approvals, asked := newApprovalHarness(press, 42, time.Second)

	tg, err := bot.New("123:test", bot.WithServerURL(api.URL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}
	set, restarts := newCommandTools(approvals)

	cfg := Config{AdminUsers: map[int64]bool{}}
	for _, id := range admins {
		cfg.AdminUsers[id] = true
	}
	return &Bot{cfg: cfg, tools: set, approvals: approvals, tg: tg}, api, asked, restarts
}

func runCommandText(b *Bot, userID int64, text string) {
	name, _ := parseCommand(text)
	cmd, _ := findCommand(name)
	b.runCommand(context.Background(), 1, userID, "", cmd)
}

func TestCommandSkipsUnregisteredTool(t *testing.T) {
	b, api, _, _ := newCommandBot(t, "")

	runCommandText(b, 42, "/queue")
	got := api.texts()
	if !strings.Contains(got, "radarr_queue_status container=") {
		t.Errorf("the registered tool did not run: %s", got)
	}
	if strings.Contains(got, "não tem") || strings.Count(got, "---") != 0 {
		t.Errorf("a tool the server lacks was reported instead of skipped: %s", got)
	}
}

func TestAdminOnlyToolRefusedForUser(t *testing.T) {
	b, api, asked, restarts := newCommandBot(t, "y")

	cmd := command{name: "restart", tools: []string{"docker_container_restart"}}
	b.runCommand(context.Background(), 1, 42, "", cmd)
	if restarts.Load() != 0 || len(asked.sent) != 0 {
		t.Fatalf("a user's restart got through: %d restarts, approvals %v", restarts.Load(), asked.sent)
	}
	if got := api.texts(); !strings.Contains(got, "/restart é só para os administradores") {
		t.Errorf("the refusal was not sent: %s", got)
	}
}
