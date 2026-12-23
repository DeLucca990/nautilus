package telegram

import (
	"strings"

	"github.com/DeLucca990/nautilus/internal/tools"
)

const botContainer = "nautilus-bot"

func botLogs(tool string, args map[string]any) bool {
	container, _ := args["container"].(string)
	return tool == "docker_container_logs" &&
		strings.EqualFold(strings.TrimPrefix(strings.TrimSpace(container), "/"), botContainer)
}

// A tool the bot does not have counts as admin only.
func adminOnly(t *tools.Tool) bool { return t == nil || !t.Everyone }

const (
	adminMark = "Admin only: the bot refuses it unless the sender is one of its admins. "
	adminNote = "The latest user message was sent by an admin of this bot."
	userNote  = "The latest user message was sent by someone who is not an admin of this bot. Tools marked Admin only are refused for them, " +
		"and so are the logs of " + botContainer + ", this bot's own container: " +
		"do not offer or attempt those; if they ask for one, say it needs an admin."
)
