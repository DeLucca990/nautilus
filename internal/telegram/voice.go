package telegram

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/DeLucca990/nautilus/internal/whisper"
)

const (
	maxVoice    = 2 * time.Minute
	maxDownload = 20 << 20 // the most Telegram lets a bot download
	hearTimeout = 3 * time.Minute
)

type transcriber interface {
	Transcribe(ctx context.Context, audio []byte) (string, error)
}

// What was heard goes to Claude and never runs as a command.
func (b *Bot) onVoice(ctx context.Context, msg *models.Message) {
	var (
		fileID  string
		size    int64
		seconds int
	)
	if v := msg.Voice; v != nil {
		fileID, size, seconds = v.FileID, v.FileSize, v.Duration
	} else {
		fileID, size, seconds = msg.Audio.FileID, msg.Audio.FileSize, msg.Audio.Duration
	}
	switch {
	case b.agent == nil:
		b.sendHTML(ctx, msg.Chat.ID, b.help(msg.From.ID))
		return
	case b.ears == nil:
		b.sendHTML(ctx, msg.Chat.ID, "Ainda não ouço áudios. Escreva a pergunta ou o pedido.")
		return
	case time.Duration(seconds)*time.Second > maxVoice:
		b.sendHTML(ctx, msg.Chat.ID, "Só ouço áudios de até 2 minutos. Mande um mais curto.")
		return
	case size > maxDownload:
		b.sendHTML(ctx, msg.Chat.ID, "O Telegram só deixa bots baixarem arquivos de até 20 MB.")
		return
	}

	if text := b.hear(ctx, msg, fileID); text != "" {
		b.onPlainWords(ctx, msg, text)
	}
}

func (b *Bot) hear(ctx context.Context, msg *models.Message, fileID string) string {
	placeholder := b.replyTo(ctx, msg, "🎙️ Ouvindo…")
	defer b.typing(ctx, msg.Chat.ID)()

	text, problem := b.transcribe(ctx, requester{chatID: msg.Chat.ID, userID: msg.From.ID, name: speaker(msg)}, fileID)
	if problem != "" {
		b.show(ctx, msg.Chat.ID, placeholder, problem)
		return ""
	}
	shown, rest := cutUTF16(text, chunkBudget)
	if rest != "" {
		shown += "…"
	}
	b.show(ctx, msg.Chat.ID, placeholder, "🎙️ <i>«"+escape(shown)+"»</i>")
	return text
}

func (b *Bot) transcribe(ctx context.Context, r requester, fileID string) (text, problem string) {
	ctx, cancel := context.WithTimeout(ctx, hearTimeout)
	defer cancel()

	select {
	case b.hearing <- struct{}{}:
		defer func() { <-b.hearing }()
	case <-ctx.Done():
		return "", "⚠️ Demorou demais. Tente de novo."
	}

	audio, err := b.download(ctx, fileID)
	if err != nil {
		log.Printf("%s: downloading the audio: %v", who(r), err)
		return "", "⚠️ Não consegui baixar o áudio do Telegram. Tente de novo."
	}
	start := time.Now()
	text, err = b.ears.Transcribe(ctx, audio)
	if err != nil {
		hint := ""
		var refused *whisper.Error
		if errors.As(err, &refused) && refused.Status == http.StatusUnauthorized {
			hint = " (is " + WhisperKeyEnv + " the API_KEY of the whisper container?)"
		}
		log.Printf("%s: transcribing the audio: %v%s", who(r), err, hint)
		if errors.Is(err, context.DeadlineExceeded) {
			return "", "⚠️ Demorou demais. Tente de novo, com um áudio mais curto."
		}
		return "", "⚠️ Não consegui ouvir: o serviço de transcrição falhou. Tente de novo em instantes, ou escreva."
	}
	log.Printf("%s: audio transcribed in %s", who(r), time.Since(start).Round(100*time.Millisecond))
	if strings.Trim(text, ". ") == "" {
		return "", "🤔 Não ouvi nada nesse áudio. Tente de novo, mais perto do microfone."
	}
	return text, ""
}

func (b *Bot) download(ctx context.Context, fileID string) ([]byte, error) {
	f, err := b.tg.GetFile(ctx, &bot.GetFileParams{FileID: fileID})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.tg.FileDownloadLink(f), nil)
	if err != nil {
		return nil, errors.New("building the download request")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("telegram answered %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err == nil && len(data) > maxDownload {
		err = errors.New("the file is over 20 MB")
	}
	return data, err
}

func (b *Bot) replyTo(ctx context.Context, msg *models.Message, text string) int {
	sent, err := b.tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:          msg.Chat.ID,
		Text:            text,
		ReplyParameters: &models.ReplyParameters{MessageID: msg.ID, AllowSendingWithoutReply: true},
	})
	if err != nil {
		log.Printf("telegram: sending to chat %d: %v", msg.Chat.ID, err)
		return 0
	}
	return sent.ID
}

func (b *Bot) show(ctx context.Context, chatID int64, messageID int, text string) {
	if messageID != 0 {
		disabled := true
		_, err := b.tg.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:             chatID,
			MessageID:          messageID,
			Text:               text,
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: &disabled},
		})
		if err == nil {
			return
		}
		log.Printf("telegram: editing message %d in chat %d: %v", messageID, chatID, err)
	}
	b.sendHTML(ctx, chatID, text)
}
