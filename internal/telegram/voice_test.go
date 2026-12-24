package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type fakeEars struct {
	text  string
	err   error
	heard []string
}

func (f *fakeEars) Transcribe(_ context.Context, audio []byte) (string, error) {
	f.heard = append(f.heard, string(audio))
	return f.text, f.err
}

func voiceBot(t *testing.T, ears *fakeEars, answers ...string) (*Bot, *fakeClaude, *fakeBotAPI) {
	t.Helper()
	claude, api := newFakeClaude(t, answers...), newFakeBotAPI(t)
	tg, err := bot.New("500:test", bot.WithServerURL(api.URL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}
	approvals, _ := newApprovalHarness("", 42, time.Second)
	set, _ := newFakeTools(approvals)
	b := &Bot{
		cfg:     Config{AllowedUsers: map[int64]bool{42: true}, AllowedChats: map[int64]bool{-100: true}},
		agent:   newTestAgent(t, claude, set),
		tg:      tg,
		ledger:  &Ledger{},
		hearing: make(chan struct{}, 1),
	}
	if ears != nil {
		b.ears = ears
	}
	return b, claude, api
}

func voice(seconds int) *models.Message {
	return &models.Message{
		ID:    5,
		Chat:  models.Chat{ID: 42, Type: models.ChatTypePrivate},
		From:  &models.User{ID: 42, FirstName: "Pedro"},
		Voice: &models.Voice{FileID: "f", Duration: seconds},
	}
}

func asked(t *testing.T, claude *fakeClaude) string {
	t.Helper()
	if len(claude.requests) != 1 {
		t.Fatalf("Claude was asked %d times", len(claude.requests))
	}
	msgs, _ := claude.requests[0]["messages"].([]any)
	content, _ := msgs[0].(map[string]any)["content"].([]any)
	return fmt.Sprint(content[0].(map[string]any)["text"])
}

func TestVoiceIsReadAsText(t *testing.T) {
	const answer = `[{"type":"text","text":"Faltou espaço."}]`
	group := voice(4)
	group.Chat = models.Chat{ID: -100, Type: models.ChatTypeSupergroup}
	group.ReplyToMessage = &models.Message{From: &models.User{ID: 500}, Text: "Dune: import failed"}
	audio := voice(0)
	audio.Voice, audio.Audio = nil, &models.Audio{FileID: "f", Duration: 4}

	for _, c := range []struct {
		name, heard, want string
		msg               *models.Message
	}{
		{"voice", "Por que o Dune não baixou?", "Por que o Dune não baixou?", voice(4)},
		{"audio file", "Por que o Dune não baixou?", "Por que o Dune não baixou?", audio},
		{"never a command", "/reset", "/reset", voice(4)},
		{"a reply in a group", "Por quê?", "<reply_to from=\"bot\">\nDune: import failed\n</reply_to>\n\nPedro: Por quê?", group},
	} {
		ears := &fakeEars{text: c.heard}
		b, claude, api := voiceBot(t, ears, message("end_turn", answer))
		b.authorize(b.handle)(context.Background(), b.tg, &models.Update{Message: c.msg})
		if len(ears.heard) != 1 || ears.heard[0] != "OggS" {
			t.Errorf("%s: whisper got %q", c.name, ears.heard)
		}
		if got := asked(t, claude); got != c.want {
			t.Errorf("%s: Claude got %q, want %q", c.name, got, c.want)
		}
		if got := api.texts(); !strings.Contains(got, "🎙️ <i>«"+c.heard+"»</i>") || !strings.Contains(got, "Faltou espaço.") {
			t.Errorf("%s: the chat:\n%s", c.name, got)
		}
	}
}

func TestVoiceNotForTheBotIsIgnored(t *testing.T) {
	stranger, chatter := voice(4), voice(4)
	stranger.From = &models.User{ID: 7}
	chatter.Chat = models.Chat{ID: -100, Type: models.ChatTypeSupergroup}
	for name, msg := range map[string]*models.Message{"a stranger": stranger, "group chatter": chatter} {
		ears := &fakeEars{text: "oi"}
		b, _, api := voiceBot(t, ears)
		b.authorize(b.handle)(context.Background(), b.tg, &models.Update{Message: msg})
		if len(ears.heard) != 0 || api.texts() != "" {
			t.Errorf("%s: heard %d, answered %q", name, len(ears.heard), api.texts())
		}
	}
}

func TestVoiceThatCannotBeRead(t *testing.T) {
	for _, c := range []struct {
		name  string
		ears  *fakeEars
		msg   *models.Message
		noLLM bool
		want  string
	}{
		{"off", nil, voice(4), false, "Ainda não ouço áudios"},
		{"no Claude", &fakeEars{text: "x"}, voice(4), true, "Linguagem natural está desligada"},
		{"too long", &fakeEars{text: "x"}, voice(121), false, "até 2 minutos"},
		{"silence", &fakeEars{text: " ... "}, voice(4), false, "Não ouvi nada"},
		{"down", &fakeEars{err: errors.New("connection refused")}, voice(4), false, "serviço de transcrição falhou"},
		{"slow", &fakeEars{err: context.DeadlineExceeded}, voice(4), false, "Demorou demais"},
	} {
		b, claude, api := voiceBot(t, c.ears)
		if c.noLLM {
			b.agent = nil
		}
		b.handle(context.Background(), nil, &models.Update{Message: c.msg})
		if got := api.texts(); !strings.Contains(got, c.want) || len(claude.requests) != 0 {
			t.Errorf("%s: %q, asked %d", c.name, got, len(claude.requests))
		}
		if len(b.hearing) != 0 {
			t.Errorf("%s: the turn was not given back", c.name)
		}
	}
}

func TestConfigWhisper(t *testing.T) {
	base := map[string]string{TokenEnv: "123:abc", AllowedUsersEnv: "42",
		WhisperURLEnv: "http://localhost:9000/asr?language=pt&output=txt", WhisperKeyEnv: "segredo"}
	setEnv(t, base)
	if cfg, err := LoadConfig(); err != nil || cfg.WhisperURL != base[WhisperURLEnv] || cfg.WhisperKey != "segredo" {
		t.Errorf("%q, %v", cfg.WhisperURL, err)
	}
	base[WhisperURLEnv] = "http://localhost:9000"
	setEnv(t, base)
	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), WhisperURLEnv) {
		t.Errorf("without the path: %v", err)
	}
}
