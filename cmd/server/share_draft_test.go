package main

import (
	"net/url"
	"testing"

	"github.com/lukasschwab/tiir/pkg/text"
)

func TestShareDraft(t *testing.T) {
	for _, tt := range []struct {
		name string
		q    url.Values
		want text.Text
	}{
		{"dedicated fields win", url.Values{
			"url": {" https://example.com/a?x=1&y=2 "}, "title": {" Title "},
			"author": {" Author "}, "text": {"Other\nhttps://example.com/b"},
		}, text.Text{URL: "https://example.com/a?x=1&y=2", Title: "Title", Author: "Author"}},
		{"Android title and link", url.Values{"text": {"Article title\n<http://example.com/a>"}},
			text.Text{URL: "http://example.com/a", Title: "Article title"}},
		{"Android bare link with dedicated title", url.Values{"text": {"https://example.com/a"}, "title": {"Title"}},
			text.Text{URL: "https://example.com/a", Title: "Title"}},
		{"invalid URL falls back to text", url.Values{"url": {"ftp://example.com/a"}, "text": {"https://example.com/a"}},
			text.Text{URL: "https://example.com/a"}},
		{"no valid link", url.Values{"url": {"https:///a"}, "text": {"file:///a //example.com/a https://"}},
			text.Text{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := shareDraft(tt.q); got != tt.want {
				t.Errorf("shareDraft(%v) = %+v; want %+v", tt.q, got, tt.want)
			}
		})
	}
}
