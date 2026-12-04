package pack

import (
	"errors"
	"strings"
	"testing"
)

func TestPackRespectsBudget(t *testing.T) {
	snippets := []Snippet{
		{ID: "high", Score: 0.9, Content: strings.Repeat("a", 40)},
		{ID: "mid", Score: 0.5, Content: strings.Repeat("b", 40)},
		{ID: "low", Score: 0.1, Content: strings.Repeat("c", 40)},
	}
	block, err := Pack(snippets, Options{Budget: 25, CharsPerToken: 4})
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	if len(block.Used) != 2 {
		t.Fatalf("used = %v, want two snippets", block.Used)
	}
	if block.Used[0] != "high" || block.Used[1] != "mid" {
		t.Errorf("used order = %v", block.Used)
	}
	if len(block.Skipped) != 1 || block.Skipped[0] != "low" {
		t.Errorf("skipped = %v, want [low]", block.Skipped)
	}
	if block.Tokens > 25 {
		t.Errorf("tokens = %d, over budget", block.Tokens)
	}
	if strings.Count(block.Text, "\n\n") != 1 {
		t.Errorf("separator count = %d, want 1", strings.Count(block.Text, "\n\n"))
	}
}

func TestPackBreaksScoreTiesByID(t *testing.T) {
	snippets := []Snippet{
		{ID: "zeta", Score: 0.4, Content: "z"},
		{ID: "alpha", Score: 0.4, Content: "a"},
	}
	block, err := Pack(snippets, Options{Budget: 16})
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	if len(block.Used) != 2 || block.Used[0] != "alpha" {
		t.Fatalf("used = %v, want alpha first", block.Used)
	}
}

func TestPackDropsBlankContent(t *testing.T) {
	block, err := Pack([]Snippet{{ID: "blank", Score: 1, Content: "   "}}, Options{Budget: 8})
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	if len(block.Used) != 0 || len(block.Skipped) != 0 || block.Text != "" {
		t.Fatalf("block = %+v, want empty", block)
	}
}

func TestPackRejectsZeroBudget(t *testing.T) {
	if _, err := Pack(nil, Options{}); !errors.Is(err, ErrBudget) {
		t.Fatalf("err = %v, want ErrBudget", err)
	}
}

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		text string
		cpt  int
		want int
	}{
		{"", 4, 0},
		{"abcd", 4, 1},
		{"abcde", 4, 2},
		{"abcdefgh", 2, 4},
		{"abc", 0, 1},
	}
	for _, tc := range cases {
		if got := EstimateTokens(tc.text, tc.cpt); got != tc.want {
			t.Errorf("EstimateTokens(%q, %d) = %d, want %d", tc.text, tc.cpt, got, tc.want)
		}
	}
}
