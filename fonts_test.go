package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFontFamilies(t *testing.T) {
	files, _ := filepath.Glob(homeDir() + "/Library/Fonts/Stengazeta*.ttf")
	if len(files) == 0 {
		t.Skip("Stengazeta not installed")
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	fams := fontFamilies(data)
	if len(fams) == 0 || fams[0] != "Stengazeta" {
		t.Fatalf("got %v, want Stengazeta", fams)
	}
}
