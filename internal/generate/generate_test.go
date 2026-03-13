package generate

import (
	"strings"
	"testing"
)

func TestPasswordIncludesRequestedSets(t *testing.T) {
	value, err := Password(PasswordOptions{
		Length:      24,
		UseSymbols:  true,
		UseUpper:    true,
		NoAmbiguous: true,
	})
	if err != nil {
		t.Fatalf("Password returned error: %v", err)
	}

	if len(value) != 24 {
		t.Fatalf("expected password length 24, got %d", len(value))
	}

	if !containsAny(value, symbolChars) {
		t.Fatal("expected password to contain at least one symbol")
	}
	if !containsAny(value, upperChars) {
		t.Fatal("expected password to contain at least one uppercase letter")
	}
	if strings.ContainsAny(value, "0O1Il") {
		t.Fatal("expected password to exclude ambiguous characters")
	}
}

func TestTokenLength(t *testing.T) {
	value, err := Token(64, false)
	if err != nil {
		t.Fatalf("Token returned error: %v", err)
	}
	if len(value) != 64 {
		t.Fatalf("expected token length 64, got %d", len(value))
	}
}

func TestPassphraseWordCount(t *testing.T) {
	value, err := Passphrase(PassphraseOptions{
		Words:     5,
		Separator: "-",
		Language:  "en",
	})
	if err != nil {
		t.Fatalf("Passphrase returned error: %v", err)
	}

	if got := len(strings.Split(value, "-")); got != 5 {
		t.Fatalf("expected 5 words, got %d", got)
	}
}

func TestPassphraseFrenchWordList(t *testing.T) {
	value, err := Passphrase(PassphraseOptions{
		Words:     4,
		Separator: "-",
		Language:  "fr",
	})
	if err != nil {
		t.Fatalf("Passphrase returned error: %v", err)
	}

	if got := len(strings.Split(value, "-")); got != 4 {
		t.Fatalf("expected 4 words, got %d", got)
	}
}

func containsAny(value, chars string) bool {
	for _, char := range chars {
		if strings.ContainsRune(value, char) {
			return true
		}
	}
	return false
}
