package ai

import "testing"

func TestParseTaggedInt_Simple(t *testing.T) {
	n, err := parseTaggedInt("TARGET_ID", "TARGET_ID:2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 2 {
		t.Fatalf("expected 2, got %d", n)
	}
}

func TestParseTaggedInt_WhitespaceAndNewlines(t *testing.T) {
	n, err := parseTaggedInt("TARGET_ID", "  TARGET_ID:  10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 10 {
		t.Fatalf("expected 10, got %d", n)
	}
}

func TestParseTaggedInt_ExtraText(t *testing.T) {
	n, err := parseTaggedInt("VOTE_ID", "OK! VOTE_ID:3 thanks")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 {
		t.Fatalf("expected 3, got %d", n)
	}
}

func TestParseTaggedInt_MissingTag(t *testing.T) {
	_, err := parseTaggedInt("TARGET_ID", "VOTE_ID:1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestParseTaggedInt_NotANumber(t *testing.T) {
	_, err := parseTaggedInt("TARGET_ID", "TARGET_ID:two")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
