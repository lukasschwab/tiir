package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"

	"strings"

	"github.com/lukasschwab/tiir/pkg/text"
	"github.com/lukasschwab/tiir/pkg/tir"
)

//go:embed share.tmpl
var shareHTML string

var shareTemplate = template.Must(template.New("share").Parse(shareHTML))

func showDraft(w http.ResponseWriter, draft text.Text, needsKey bool, message string, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	if err := shareTemplate.Execute(w, struct {
		text.Text
		NeedsKey bool
		Message  string
	}{draft, needsKey, message}); err != nil {
		log.Printf("error rendering share form: %v", err)
	}
}

func saveDraft(w http.ResponseWriter, r *http.Request, app tir.Interface, needsKey bool) {
	field := func(name string) string { return strings.TrimSpace(r.PostFormValue(name)) }
	draft := text.Text{Title: field("title"), URL: field("url"), Author: field("author"), Note: field("note")}
	if !validShareURL(draft.URL) {
		showDraft(w, draft, needsKey, "Enter an HTTP or HTTPS URL.", http.StatusBadRequest)
		return
	}
	if err := draft.Validate(); err != nil {
		showDraft(w, draft, needsKey, err.Error(), http.StatusBadRequest)
		return
	}
	created, err := app.Create(&draft)
	if err != nil {
		log.Printf("error saving shared text: %v", err)
		showDraft(w, draft, needsKey, "Could not save this text. Try again.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/texts#"+created.ID, http.StatusSeeOther)
}
