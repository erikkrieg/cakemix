package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/erikkrieg/cakemix/internal/template"
	"github.com/erikkrieg/cakemix/internal/values"
	"github.com/spf13/cobra"
)

var valuesFile string
var outputDir string
var ignorePrompts bool
var renderMode string
var rootCmd = &cobra.Command{
	Use:   "cakemix [template_dir]",
	Short: "Create files using Go templating",
	Long:  "Create files using Go templating",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			cmd.Help()
			return
		}
		if renderMode != "html" && renderMode != "text" {
			cobra.CheckErr(fmt.Errorf("invalid --render-mode %q (expected html or text)", renderMode))
		}
		templateDir := args[0]
		valuesRelPath := filepath.Join(templateDir, valuesFile)
		vals, err := values.ParseFile(valuesRelPath, ignorePrompts)
		cobra.CheckErr(err)
		fmt.Printf("Generating file from %s to %s\n", templateDir, outputDir)
		tpl := template.New(vals, templateDir, outputDir).IgnoreFile(valuesRelPath)
		if renderMode == "text" {
			tpl.UseTextRenderer()
		}
		cobra.CheckErr(tpl.Render())
	},
}

func init() {
	rootCmd.Flags().StringVar(&renderMode, "render-mode", "html", "Render file contents with html/template or text/template (html or text)")
	rootCmd.Flags().StringVarP(
		&valuesFile,
		"values-file", "f", "cakemix.yaml", "YAML file containing prompts and default data",
	)
	rootCmd.Flags().StringVarP(
		&outputDir,
		"output-dir", "o", "", "Write templates to this dir",
	)
	rootCmd.Flags().BoolVarP(
		&ignorePrompts,
		"ignore-prompts", "i", false, "Do not prompt for values",
	)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
