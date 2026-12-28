package ui

import (
	"bufio"
	"strings"
	"testing"
)

func TestMessage(t *testing.T) {
	var b strings.Builder
	c := Console{in: bufio.NewReader(strings.NewReader("send hello   world\n")), out: &b}
	cmd, err := c.ReadCommand()
	if err != nil || cmd.Args[0] != "hello   world" {
		t.Fatal(cmd, err)
	}
	c.PrintMessage("x", "\x1b[2J", "hello\nworld", "now")
	if strings.Contains(b.String(), "\x1b") || !strings.Contains(b.String(), "hello world") {
		t.Fatal(b.String())
	}
}
