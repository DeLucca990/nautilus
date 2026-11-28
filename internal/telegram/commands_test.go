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
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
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

		w.Header().Set("Content-Type", "application/json")
		switch method {
		case "sendMessage", "sendDocument":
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

// newCommandServer registers read tools that echo the container they got, and
// docker_container_restart. sonarr_queue_status is left out, as on a server
// without Sonarr.
func newCommandServer(t *testing.T) (url string, restarts *atomic.Int32) {
	t.Helper()
	restarts = &atomic.Int32{}
	server := sdk.NewServer(&sdk.Implementation{Name: "fake", Version: "1"}, nil)

	type args struct {
		Container string `json:"container,omitempty"`
	}
	echo := func(_ context.Context, req *sdk.CallToolRequest, in args) (*sdk.CallToolResult, any, error) {
		text := fmt.Sprintf("%s container=%s", req.Params.Name, in.Container)
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: text}}}, nil, nil
	}
	read := &sdk.ToolAnnotations{ReadOnlyHint: true}
	sdk.AddTool(server, &sdk.Tool{Name: "docker_container_logs", Annotations: read}, echo)
	sdk.AddTool(server, &sdk.Tool{Name: "radarr_queue_status", Annotations: read}, echo)
	sdk.AddTool(server, &sdk.Tool{Name: "docker_container_restart", Annotations: &sdk.ToolAnnotations{DestructiveHint: new(true)}},
		func(_ context.Context, req *sdk.CallToolRequest, in args) (*sdk.CallToolResult, any, error) {
			if pending, err := confirmed(req, "Restart the container "+in.Container+"?", "fp-"+in.Container); pending != nil || err != nil {
				return pending, nil, err
			}
			restarts.Add(1)
			return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: in.Container + " is running again"}}}, nil, nil
		})

	handler := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server },
		&sdk.StreamableHTTPOptions{Stateless: true, DisableLocalhostProtection: true},
	)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+testToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s.URL, restarts
}

func newCommandBot(t *testing.T, press string, admins ...int64) (*Bot, *fakeBotAPI, *fakeTelegram, *atomic.Int32) {
	t.Helper()
	url, restarts := newCommandServer(t)
	api := newFakeBotAPI(t)
	approvals, asked := newApprovalHarness(press, 42, time.Second)

	tg, err := bot.New("123:test", bot.WithServerURL(api.URL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}
	m := NewMCP(url, testToken, approvals.Elicit)
	t.Cleanup(m.Close)

	cfg := Config{AdminUsers: map[int64]bool{}}
	for _, id := range admins {
		cfg.AdminUsers[id] = true
	}
	return &Bot{cfg: cfg, mcp: m, approvals: approvals, tg: tg}, api, asked, restarts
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
