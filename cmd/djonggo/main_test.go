package main

import (
	"strings"
	"testing"
)

func TestPlaygroundGenerationAndLinks(t *testing.T) {
	pg := renderPlaygroundPage()
	for _, needle := range []string{
		"DjongGO Live Playground",
		"Reactive Signals Micro-Client",
		"function signal",
		"function computed",
		"function effect",
		`href="./playground.html"`,
	} {
		if !strings.Contains(pg, needle) {
			t.Fatalf("expected playground.html to contain %q", needle)
		}
	}

	docPage := renderPage("Getting Started - DjongGO", "en", "getting-started", "# Hello", "", "")
	if !strings.Contains(docPage, "../playground.html") {
		t.Fatalf("expected docs page sidebar/topbar to link to playground.html")
	}

	homePage := renderPage("DjongGO Documentation", "en", "", "# Home", "", "")
	if !strings.Contains(homePage, "./playground.html") {
		t.Fatalf("expected landing page sidebar/topbar to link to playground.html")
	}
}
