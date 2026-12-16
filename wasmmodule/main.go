package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"strings"

	"net/http"
	"net/url"

	"honnef.co/go/js/dom/v2"
)

//go:embed doc.html.tmpl
var tmplRaw string
var tmpl = template.Must(template.New("embedded").Parse(tmplRaw))

func main() {
	if err := run(); err != nil {
		fmt.Println("Error running:", err)
		body().SetInnerHTML("Error running: " + err.Error())
	}
}

func run() error {
	params, err := url.ParseQuery(strings.TrimPrefix(dom.GetWindow().Location().Search(), "?"))
	if err != nil {
		return fmt.Errorf("Error parsing query parameters: %w", err)
	}
	if params.Get("url") == "" {
		return fmt.Errorf("Missing 'url' query parameter")
	}

	body().SetInnerHTML("Fetching and rendering document...")

	doc, err := http.Get(dom.GetWindow().Location().Origin() + "/proxy?url=" + params.Get("url"))
	if err != nil {
		return fmt.Errorf("Error making HTTP GET request: %w", err)
	}
	defer doc.Body.Close()
	if doc.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request failed with status: %s", doc.Status)
	}
	bodyBytes, err := io.ReadAll(doc.Body)
	if err != nil {
		return fmt.Errorf("Error reading response body: %w", err)
	}

	var docJSON map[string]any
	if err := json.Unmarshal(bodyBytes, &docJSON); err != nil {
		return fmt.Errorf("Error unmarshalling JSON: %w", err)
	}

	var rendered strings.Builder
	if err := tmpl.Execute(&rendered, map[string]any{
		"DocumentRaw": string(bodyBytes),
		"Document":    docJSON,
	}); err != nil {
		return fmt.Errorf("Error executing template: %w", err)
	}

	body().SetInnerHTML(rendered.String())

	return nil
}

func body() dom.HTMLElement {
	return dom.GetWindow().Document().(interface{ Body() dom.HTMLElement }).Body()
}
