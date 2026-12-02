package main

import (
	"net/url"
	"strings"
	"unicode"

	"github.com/lukasschwab/tiir/pkg/text"
)

// shareDraft parses shared fields without fetching metadata or saving anything.
func shareDraft(q url.Values) text.Text {
	draft := text.Text{
		Title:  strings.TrimSpace(q.Get("title")),
		Author: strings.TrimSpace(q.Get("author")),
	}
	if s := strings.TrimSpace(q.Get("url")); validShareURL(s) {
		draft.URL = s
	}

	// Android often sends the title and link together in text.
	shared := strings.TrimSpace(q.Get("text"))
	offset := 0
	for _, word := range strings.Fields(shared) {
		start := offset + strings.Index(shared[offset:], word)
		offset = start + len(word)
		link := strings.Trim(word, "<>\"")
		if !validShareURL(link) {
			continue
		}
		if draft.URL == "" {
			draft.URL = link
		}
		if draft.Title == "" {
			draft.Title = strings.TrimSpace(shared[:start])
			if draft.Title == "" {
				draft.Title = strings.TrimSpace(shared[offset:])
			}
		}
		break
	}
	return draft
}

func validShareURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") &&
		u.Hostname() != "" && strings.IndexFunc(s, unicode.IsSpace) < 0
}
