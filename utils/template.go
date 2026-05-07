package utils

import (
	"bytes"
	"fmt"
	"html/template"
	tmpl "text/template"
)

// RenderText renders a Go text/template against data and returns the
// resulting string. Equivalent to the Scriban-based TemplateRenderUtil
// in .NET and the StringTemplate-based renderer in Java — the chosen
// engine is the runtime's idiomatic one in each port.
func RenderText(name, source string, data any) (string, error) {
	t, err := tmpl.New(name).Parse(source)
	if err != nil {
		return "", fmt.Errorf("parse: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute: %w", err)
	}
	return buf.String(), nil
}

// RenderHTML renders an html/template (auto-escaping) against data.
// Use this for any template whose output is rendered as HTML to
// preserve XSS safety guarantees.
func RenderHTML(name, source string, data any) (string, error) {
	t, err := template.New(name).Parse(source)
	if err != nil {
		return "", fmt.Errorf("parse: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute: %w", err)
	}
	return buf.String(), nil
}
