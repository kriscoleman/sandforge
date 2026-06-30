package app

import (
	"net"
	"strings"
	"testing"
)

func TestFreeTCPPort(t *testing.T) {
	p, err := freeTCPPort()
	if err != nil {
		t.Fatal(err)
	}
	// It should be a usable, currently-free port we can bind.
	l, err := net.Listen("tcp", "127.0.0.1:"+p)
	if err != nil {
		t.Fatalf("freeTCPPort returned %q which is not bindable: %v", p, err)
	}
	l.Close()
}

func TestContainsAny(t *testing.T) {
	if !containsAny("the runner declared successfully now", []string{"nope", "declared successfully"}) {
		t.Error("should match")
	}
	if containsAny("nothing here", []string{"x", "y"}) {
		t.Error("should not match")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Errorf("got %q", got)
	}
	got := truncate("hello world", 5)
	if !strings.HasPrefix(got, "hello") || !strings.HasSuffix(got, "…") {
		t.Errorf("got %q", got)
	}
}

func TestIndent(t *testing.T) {
	got := indent("a\nb", "  ")
	if got != "  a\n  b" {
		t.Errorf("got %q", got)
	}
}

func TestLastLine(t *testing.T) {
	if got := lastLine("a\nb\nc\n"); got != "c" {
		t.Errorf("got %q", got)
	}
	if got := lastLine("solo"); got != "solo" {
		t.Errorf("got %q", got)
	}
}

func TestSafePrefix(t *testing.T) {
	if got := safePrefix("0123456789abcdef"); got != "01234567" {
		t.Errorf("got %q", got)
	}
	if got := safePrefix("short"); got != "short" {
		t.Errorf("got %q", got)
	}
}
