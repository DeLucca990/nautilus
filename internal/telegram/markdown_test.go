package telegram

import "testing"

func TestMarkdownBecomesHTML(t *testing.T) {
	for in, want := range map[string]string{
		"**Disco**: 62%":               "<b>Disco</b>: 62%",
		"- **Duna** (2021) e **Tron**": "- <b>Duna</b> (2021) e <b>Tron</b>",
		"**a** **b**":                  "<b>a</b> <b>b</b>",
		"**container `jellyfin` ok**":  "<b>container <code>jellyfin</code> ok</b>",
		"## Resumo\ntudo certo":        "<b>Resumo</b>\ntudo certo",
		"### **Resumo**":               "<b>Resumo</b>",
		"rode `docker ps`":             "rode <code>docker ps</code>",
		"```sh\nls **\n```\nfim":       "<pre>ls **</pre>\nfim",
		"```\naberto":                  "<pre>aberto</pre>",

		"<b>já</b> em <i>html</i>":     "<b>já</b> em <i>html</i>",
		"<pre>**x** `y`\n# z</pre>":    "<pre>**x** `y`\n# z</pre>",
		"<code>**/*.mkv **</code>":     "<code>**/*.mkv **</code>",
		"/data/**/a e /data/**/b":      "/data/**/a e /data/**/b",
		"2 ** 3 ** 4":                  "2 ** 3 ** 4",
		"*um* e nome_do_arquivo_1080p": "*um* e nome_do_arquivo_1080p",
		"**sem fim":                    "**sem fim",
		"pedido #42 na fila":           "pedido #42 na fila",
	} {
		got := chunkHTML(parseHTML(markdownToHTML(in)), 3000)
		if len(got) != 1 || got[0] != want {
			t.Errorf("%q:\n got %q\nwant %q", in, got, want)
		}
	}
}
