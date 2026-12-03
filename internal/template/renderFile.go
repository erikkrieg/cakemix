package template

import (
	"io"
	"io/ioutil"
	"os"

	htmltemplate "html/template"
	texttemplate "text/template"
)

func (t *Template) render(name string, template io.Reader, output io.Writer) error {
	templateBytes, err := ioutil.ReadAll(template)
	if err != nil {
		return err
	}
	var parsed interface {
		Execute(io.Writer, interface{}) error
	}
	if t.textRenderer {
		parsed, err = texttemplate.New(name).Funcs(funcMap()).Parse(string(templateBytes))
	} else {
		parsed, err = htmltemplate.New(name).Funcs(funcMap()).Parse(string(templateBytes))
	}
	if err != nil {
		return err
	}
	return parsed.Execute(output, t.values)
}

func (t *Template) renderFile(
	templatePath string, outputPath string,
) error {
	outputPath, err := renderPath(t.values, outputPath)
	if err != nil {
		return err
	}
	destFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	templateFile, err := os.Open(templatePath)
	if err != nil {
		return err
	}
	return t.render(outputPath, templateFile, destFile)
}
