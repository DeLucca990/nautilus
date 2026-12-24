package telegram

import (
	"strings"
	"unicode"
)

// Commands call tools directly, without Claude.

type command struct {
	name        string
	description string
	tools       []string
}

var toolCommands = []command{
	{name: "status", description: "O que precisa de atenção no servidor", tools: []string{"nautilus_overview"}},
	{name: "disk", description: "Uso de disco e inodes", tools: []string{"system_disk_usage"}},
	{name: "memory", description: "Memória e swap", tools: []string{"system_memory_stats"}},
	{name: "docker", description: "Status dos containers", tools: []string{"docker_container_status"}},
	{name: "queue", description: "Filas de download do Radarr e do Sonarr", tools: []string{"radarr_queue_status", "sonarr_queue_status"}},
	{name: "sessions", description: "Quem está assistindo no Jellyfin", tools: []string{"jellyfin_active_sessions"}},
}

var otherCommands = []command{
	{name: "digest", description: "Resumo das últimas 24h"},
	{name: "cost", description: "Quanto o Claude custou: hoje, 7 e 30 dias"},
	{name: "reset", description: "Começar uma conversa nova"},
	{name: "help", description: "O que este bot sabe fazer"},
}

func findCommand(name string) (command, bool) {
	for _, c := range toolCommands {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

func parseCommand(text string) (name, target string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", ""
	}
	name = text[1:]
	if i := strings.IndexFunc(name, unicode.IsSpace); i >= 0 {
		name = name[:i]
	}
	name, target, _ = strings.Cut(name, "@")
	return strings.ToLower(name), target
}

func helpText(llm, voice, admin bool) string {
	var b strings.Builder
	b.WriteString("<b>Nautilus</b>\n\n")
	for _, c := range append(toolCommands, otherCommands...) {
		b.WriteString("/" + c.name + " — " + escape(c.description) + "\n")
	}
	if llm {
		example, limit := "reinicia o jellyfin", ""
		if !admin {
			example, limit = "adiciona Duna ao Radarr", " Remover, reiniciar e mudar configurações fica com os administradores."
		}
		b.WriteString("\nOu escreva em linguagem natural: <i>por que o Dune não baixou?</i>, " +
			"<i>" + example + "</i>. Ações que mudam algo pedem sua aprovação antes." + limit + "\n\n")
		if voice {
			b.WriteString("Também pode falar, num áudio de até 2 minutos; em grupo, respondendo a uma mensagem minha.\n\n")
		}
		b.WriteString("Em grupo, eu só respondo a comandos, a uma @menção ou a uma resposta a mensagem minha.")
	} else {
		b.WriteString("\nLinguagem natural está desligada: defina ANTHROPIC_API_KEY no servidor do bot para ligar.")
	}
	return b.String()
}
