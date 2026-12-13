package main

import (
	"strings"
	"testing"
)

func TestReadPasswordPreservesSpacesUnicodeAndRejectsShort(t *testing.T) {
	password := "  secret phrase 中文  "
	got, err := readPassword("", strings.NewReader(password+"\n"), "")
	if err != nil || got != password {
		t.Fatal("stdin secret was changed", err)
	}
	got, err = readPassword("", strings.NewReader("ignored"), password)
	if err != nil || got != password {
		t.Fatal("environment secret was changed", err)
	}
	if _, err = readPassword("", strings.NewReader("short\n"), ""); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err = readPassword("", strings.NewReader(strings.Repeat("x", 1025)), ""); err == nil {
		t.Fatal("unbounded secret input")
	}
}
