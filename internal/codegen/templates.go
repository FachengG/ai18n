package codegen

import (
	"embed"
	"sync"
)

//go:embed templates/*.tmpl
var codegenTemplateFS embed.FS

var (
	codegenTemplatesOnce sync.Once
	codegenTemplates     map[string]string
)

// Template returns an embedded runtime/skeleton template from
// internal/codegen/templates. Templates are embedded so the CLI stays a single
// static binary.
func Template(name string) string {
	codegenTemplatesOnce.Do(func() {
		codegenTemplates = map[string]string{}
		entries, err := codegenTemplateFS.ReadDir("templates")
		if err != nil {
			return
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			data, err := codegenTemplateFS.ReadFile("templates/" + entry.Name())
			if err != nil {
				continue
			}
			codegenTemplates[entry.Name()] = string(data)
		}
	})
	return codegenTemplates[name]
}
