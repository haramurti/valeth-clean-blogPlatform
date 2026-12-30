package markdown

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	doc, err := Render("            Kopi *enak*\nbaris dua\n\n# Singapore\n\n### Pho & `kopi`\n\n```go\nx := 1 < 2\n```\n")
	if err != nil {
		t.Fatal(err)
	}
	html := string(doc.HTML)
	for _, want := range []string{"<p>Kopi <em>enak</em><br>\nbaris dua</p>", `<h2 id="bagian-1">Singapore</h2>`, `<h4 id="bagian-2">`, `<code class="language-go">x := 1 &lt; 2`} {
		if !strings.Contains(html, want) {
			t.Errorf("%q nggak ada di %s", want, html)
		}
	}
	if len(doc.Headings) != 2 || doc.Headings[0] != (Heading{"bagian-1", "Singapore", 0}) || doc.Headings[1] != (Heading{"bagian-2", "Pho & kopi", 2}) {
		t.Errorf("daftar isi: %+v", doc.Headings)
	}
	if doc.Plain != "Kopi enak baris dua Singapore Pho & kopi x := 1 < 2" {
		t.Errorf("teks polos: %q", doc.Plain)
	}
}

func TestRenderIsSafe(t *testing.T) {
	doc, _ := Render("<script>alert(1)</script>\n\n<img src=x onerror=alert(1)>\n\n[klik](javascript:alert(1))")
	html := string(doc.HTML)
	if strings.Contains(html, "<script") || strings.Contains(html, "<img") || strings.Contains(html, "javascript:") {
		t.Errorf("nggak aman: %s", html)
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Errorf("teksnya harusnya tetap tampil: %s", html)
	}
}
