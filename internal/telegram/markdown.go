package telegram

import (
	"regexp"
	"strings"
)

var (
	codeSpan  = regexp.MustCompile("(?s)<pre>.*?(?:</pre>|$)|<code[^>]*>.*?</code>|```.*?(?:```|$)|`[^`\n]+`")
	fence     = regexp.MustCompile("(?s)^```(?:[\\w+#-]*\n)?(.*?)\n?(?:```)?$")
	mdHeading = regexp.MustCompile(`(?m)^#{1,6}[ \t]+(.+?)[ \t]*#*$`)
	mdBold    = regexp.MustCompile(`(^|[^\w/*])\*\*([^\s*](?:[^*\n]*[^\s*])?)\*\*`)
)

func markdownToHTML(s string) string {
	var (
		b     strings.Builder
		codes []string
	)
	last := 0
	for _, m := range codeSpan.FindAllStringIndex(s, -1) {
		b.WriteString(s[last:m[0]])
		b.WriteByte(0)
		codes = append(codes, codeHTML(s[m[0]:m[1]]))
		last = m[1]
	}
	b.WriteString(s[last:])

	text := mdHeading.ReplaceAllStringFunc(b.String(), func(line string) string {
		title := mdHeading.FindStringSubmatch(line)[1]
		return "<b>" + strings.ReplaceAll(title, "**", "") + "</b>"
	})
	text = mdBold.ReplaceAllString(text, "$1<b>$2</b>")

	for _, c := range codes {
		text = strings.Replace(text, "\x00", c, 1)
	}
	return text
}

func codeHTML(s string) string {
	switch {
	case strings.HasPrefix(s, "```"):
		return "<pre>" + fence.FindStringSubmatch(s)[1] + "</pre>"
	case strings.HasPrefix(s, "`"):
		return "<code>" + strings.Trim(s, "`") + "</code>"
	}
	return s
}
