// Package pack assembles retrieved snippets into a token-bounded context block.
package pack

import (
	"errors"
	"sort"
	"strings"
)

// Snippet is a single retrieved fragment with provenance and a ranking score.
type Snippet struct {
	ID      string  `json:"id"`
	Source  string  `json:"source"`
	Score   float64 `json:"score"`
	Content string  `json:"content"`
}

// Options controls block assembly. Zero values fall back to defaults.
type Options struct {
	Budget        int
	CharsPerToken int
	Separator     string
}

// Block reports the packed text together with accounting metadata.
type Block struct {
	Text    string   `json:"text"`
	Tokens  int      `json:"tokens"`
	Used    []string `json:"used"`
	Skipped []string `json:"skipped"`
}

// ErrBudget reports a non-positive token budget.
var ErrBudget = errors.New("pack: budget must be positive")

const defaultCharsPerToken = 4

func (o Options) withDefaults() Options {
	if o.CharsPerToken <= 0 {
		o.CharsPerToken = defaultCharsPerToken
	}
	if o.Separator == "" {
		o.Separator = "\n\n"
	}
	return o
}

// EstimateTokens approximates a token count from character length.
func EstimateTokens(text string, charsPerToken int) int {
	if charsPerToken <= 0 {
		charsPerToken = defaultCharsPerToken
	}
	if text == "" {
		return 0
	}
	n := len(text) / charsPerToken
	if len(text)%charsPerToken != 0 {
		n++
	}
	if n == 0 {
		n = 1
	}
	return n
}

// Pack orders snippets by descending score, breaking ties on ID, and appends
// whole snippets until the next one would exceed the token budget.
func Pack(snippets []Snippet, opts Options) (Block, error) {
	opts = opts.withDefaults()
	if opts.Budget <= 0 {
		return Block{}, ErrBudget
	}
	ordered := make([]Snippet, 0, len(snippets))
	for _, s := range snippets {
		if strings.TrimSpace(s.Content) == "" {
			continue
		}
		ordered = append(ordered, s)
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Score != ordered[j].Score {
			return ordered[i].Score > ordered[j].Score
		}
		return ordered[i].ID < ordered[j].ID
	})

	sepTokens := EstimateTokens(opts.Separator, opts.CharsPerToken)
	block := Block{}
	parts := make([]string, 0, len(ordered))
	for _, s := range ordered {
		cost := EstimateTokens(s.Content, opts.CharsPerToken)
		if len(parts) > 0 {
			cost += sepTokens
		}
		if block.Tokens+cost > opts.Budget {
			block.Skipped = append(block.Skipped, s.ID)
			continue
		}
		parts = append(parts, s.Content)
		block.Tokens += cost
		block.Used = append(block.Used, s.ID)
	}
	block.Text = strings.Join(parts, opts.Separator)
	return block, nil
}
