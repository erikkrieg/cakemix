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
	err := render("main.rs", values.Values{"body": "let _ = &value;"}, strings.NewReader(source), &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != want {
		t.Errorf("rendered source = %q, want %q", got.String(), want)
	}
}
