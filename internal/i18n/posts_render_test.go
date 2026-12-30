package i18n

import (
	"strings"
	"testing"
	"unicode"

	"valeth-clean-blogPlatform/internal/markdown"
)

// Semua huruf di terjemahan harus tetap ada setelah dirender
func TestTranslationsSurviveMarkdown(t *testing.T) {
	letters := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return r
			}
			return -1
		}, s)
	}
	for _, lang := range Languages {
		for id, post := range lang.Posts {
			doc, err := markdown.Render(post.Content)
			if err != nil || letters(doc.Plain) != letters(post.Content) {
				t.Errorf("%s %d berubah: %v %q", lang.Tag, id, err, doc.Plain)
			}
		}
	}
}
