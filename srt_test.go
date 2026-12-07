package main

import "testing"

func TestParseSRT(t *testing.T) {
	src := "\ufeff1\r\n00:00:00,320 --> 00:00:06,960\r\nЧто если открылась вторая касса\r\nи вторая строка\r\n\r\n" +
		"2\r\n00:00:07.000 --> 00:00:08.320\r\nСвободная касса!\r\n"
	cues, err := ParseSRT([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 {
		t.Fatalf("got %d cues, want 2", len(cues))
	}
	if cues[0].Start != 0.32 || cues[0].End != 6.96 {
		t.Fatalf("bad first cue times: %+v", cues[0])
	}
	if cues[0].Text != "Что если открылась вторая касса\nи вторая строка" {
		t.Fatalf("bad first cue text: %q", cues[0].Text)
	}
	if cues[1].Start != 7 || cues[1].End != 8.32 || cues[1].Text != "Свободная касса!" {
		t.Fatalf("bad second cue: %+v", cues[1])
	}
}

func TestParseSRTEmpty(t *testing.T) {
	if _, err := ParseSRT([]byte("hello")); err == nil {
		t.Fatal("expected error for text without cues")
	}
}
