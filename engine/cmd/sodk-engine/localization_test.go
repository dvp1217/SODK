package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeStrategyAcceptsRussianNamesAndLegacyIDs(t *testing.T) {
	cases := map[string]string{
		"все": "all", "ЭКОНОМИЧНЫЙ": "economy", "Сбалансированный": "balanced",
		"короткие зоны": "precision", "доступные места": "access", "balanced": "balanced",
	}
	for input, expected := range cases {
		actual, ok := normalizeStrategy(input)
		if !ok || actual != expected {
			t.Errorf("normalizeStrategy(%q) = %q, %t; want %q, true", input, actual, ok, expected)
		}
	}
	if _, ok := normalizeStrategy("случайный"); ok {
		t.Fatal("unknown Russian strategy name must be rejected")
	}
}

func TestReadProjectDataRejectsUnknownFieldsAndAcceptsTemplate(t *testing.T) {
	projectTemplate := filepath.Join("..", "..", "testproject", "fixtures", "project-data.template.json")
	if _, err := readProjectData(projectTemplate); err != nil {
		t.Fatalf("read project template: %v", err)
	}
	unknown := filepath.Join(t.TempDir(), "unknown.json")
	if err := os.WriteFile(unknown, []byte(`{"schemaVersion":1,"mystery":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readProjectData(unknown); err == nil {
		t.Fatal("unknown project-data fields must not be silently ignored")
	}
}
