package message

import (
	"strings"

	"golang.org/x/net/html"
)

// blockElements start on a new line when HTML is turned into text
var blockElements = map[string]bool{
	"address": true, "article": true, "blockquote": true, "div": true, "dl": true, "dt": true, "dd": true,
	"fieldset": true, "figure": true, "footer": true, "form": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "header": true, "hr": true, "li": true, "main": true, "nav": true, "ol": true, "p": true,
	"pre": true, "section": true, "table": true, "tr": true, "ul": true,
}

// hiddenElements have content that is never shown as text
var hiddenElements = map[string]bool{"head": true, "script": true, "style": true, "template": true, "title": true}

// HTMLToText turns an HTML email body into plain text: the text of its elements, with block elements and line breaks on
// lines of their own and links followed by their address
func HTMLToText(source string) string {
	if len(source) < 1 {
		return ""
	}

	var (
		builder   strings.Builder
		tokenizer = html.NewTokenizer(strings.NewReader(source))
		hidden    = 0
		links     []string

		// space is whether whitespace came after the last text, so text in the next element is separated from it,
		// while text split only by inline tags, as in <b>12%</b>., stays together
		space = false
	)

	newLine := func() {
		text := builder.String()

		if len(text) > 0 && !strings.HasSuffix(text, "\n") {
			builder.WriteString("\n")
		}
	}

	for {
		tokenType := tokenizer.Next()

		switch tokenType {
		case html.ErrorToken:
			return tidyLines(builder.String())
		case html.TextToken:
			if hidden > 0 {
				continue
			}

			raw := string(tokenizer.Text())
			text := strings.Join(strings.Fields(raw), " ")

			if len(text) < 1 {
				space = space || len(raw) > 0

				continue
			}

			current := builder.String()
			leading := strings.TrimLeft(raw, " \t\r\n\f") != raw

			if (space || leading) && len(current) > 0 && !strings.HasSuffix(current, "\n") && !strings.HasSuffix(current, " ") {
				builder.WriteString(" ")
			}

			builder.WriteString(text)
			space = strings.TrimRight(raw, " \t\r\n\f") != raw
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttributes := tokenizer.TagName()
			tag := string(name)

			if hiddenElements[tag] && tokenType == html.StartTagToken {
				hidden++

				continue
			}

			if tag == "br" || blockElements[tag] {
				newLine()
			}

			if tag == "a" && tokenType == html.StartTagToken {
				href := ""

				for hasAttributes {
					var key, value []byte

					key, value, hasAttributes = tokenizer.TagAttr()

					if string(key) == "href" {
						href = string(value)
					}
				}

				links = append(links, href)
			}
		case html.EndTagToken:
			name, _ := tokenizer.TagName()
			tag := string(name)

			if hiddenElements[tag] {
				if hidden > 0 {
					hidden--
				}

				continue
			}

			if blockElements[tag] {
				newLine()
			}

			if tag == "a" && len(links) > 0 {
				href := links[len(links)-1]
				links = links[:len(links)-1]

				if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
					if !strings.HasSuffix(builder.String(), href) {
						builder.WriteString(" (")
						builder.WriteString(href)
						builder.WriteString(")")
					}
				}
			}
		}
	}
}

// tidyLines trims each line and leaves at most one blank line in a row
func tidyLines(text string) string {
	lines := strings.Split(text, "\n")
	result := make([]string, 0, len(lines))
	blank := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if len(line) < 1 {
			if !blank && len(result) > 0 {
				result = append(result, "")
			}

			blank = true

			continue
		}

		blank = false
		result = append(result, line)
	}

	return strings.TrimSpace(strings.Join(result, "\n"))
}
