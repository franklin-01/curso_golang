package main

import (
	"strings"
	"testing"
)

func TestRecibo(t *testing.T) {
	var s strings.Builder
	recibo(&s, []Item{{"x", 3, 2}})
	if s.String() != "x: 3 x 2 = 6\nTotal: 6\n" {
		t.Errorf("recibo escreveu %q", s.String())
	}
}
