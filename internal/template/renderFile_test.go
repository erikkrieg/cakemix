package template

import (
	"strings"
	"testing"

	"github.com/erikkrieg/cakemix/internal/values"
)

func TestRenderPreservesSourceText(t *testing.T) {
	const source = "fn main() -> std::io::Result<()> {\n    {{ .body }}\n}\n"
	const want = "fn main() -> std::io::Result<()> {\n    let _ = &value;\n}\n"
	var got strings.Builder
	tmpl := New(values.Values{"body": "let _ = &value;"}, "", "")
	tmpl.UseTextRenderer()
	err := tmpl.render("main.rs", strings.NewReader(source), &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != want {
		t.Errorf("rendered source = %q, want %q", got.String(), want)
	}
}

func TestDefaultRendererEscapesHTML(t *testing.T) {
	tmpl := New(values.Values{"name": "A & B"}, "", "")
	var got strings.Builder
	if err := tmpl.render("index.html", strings.NewReader("<p>{{ .name }}</p>"), &got); err != nil {
		t.Fatal(err)
	}
	if want := "<p>A &amp; B</p>"; got.String() != want {
		t.Errorf("rendered HTML = %q, want %q", got.String(), want)
	}
}
