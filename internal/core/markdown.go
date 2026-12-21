package core

import (
	"regexp"
	"strings"
)

var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

// StripComments removes HTML comments (template placeholders).
func StripComments(s string) string {
	return htmlComment.ReplaceAllString(s, "")
}

// Section returns the trimmed body of the first "## " heading that starts with
// name, with HTML comments removed. It returns "" when absent or unfilled.
func Section(content, name string) string {
	var out []string
	inside := false
	for _, line := range strings.Split(StripComments(strings.ReplaceAll(content, "\r\n", "\n")), "\n") {
		if strings.HasPrefix(line, "## ") {
			if inside {
				break
			}
			inside = strings.HasPrefix(line, "## "+name)
			continue
		}
		if inside {
			out = append(out, line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// OneLine collapses all whitespace, newlines included, so user text cannot
// inject headings or extra bullets into a bank file.
func OneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
