package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Run with EDITROOM_LIVE=1 to import into the open Editroom project.
func TestImportLive(t *testing.T) {
	if os.Getenv("EDITROOM_LIVE") == "" {
		t.Skip("set EDITROOM_LIVE=1")
	}
	path := filepath.Join(t.TempDir(), "live.srt")
	body := "1\n00:00:01,000 --> 00:00:02,000\nТест\n\n2\n00:00:03,000 --> 00:00:04,500\nВторой\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	a := NewApp()
	a.ctx = context.Background()
	res, err := a.ImportSRT(ImportRequest{Path: path, Family: "Stengazeta", Size: 72, Color: "#FFD400"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 2 || res.Track == "" {
		t.Fatalf("bad result: %+v", res)
	}
	t.Logf("imported %d cues on %s (%v..%v) warnings=%v", res.Count, res.Track, res.Start, res.End, res.Warnings)
}
