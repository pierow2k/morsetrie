// White-box tests for unexported functions in the morsetrie package.
package morsetrie

import (
	"errors"
	"strings"
	"testing"
)

// TestDecodeBufferBoundary places a four-byte rune across or just after a full buffer.
func TestDecodeBufferBoundary(t *testing.T) {
	t.Parallel()

	trie := Trie{Nodes: []Node{
		{Child: [2]int16{1, 2}},
		{Val: 'E'},
		{Val: '\U0010ffff'},
	}}

	for _, count := range []int{maxInitialCapacity - 1, maxInitialCapacity, maxInitialCapacity + 1} {
		input := strings.Repeat(".  ", count) + "- / .."
		want := strings.Repeat("E", count) + "\U0010ffff ?"

		if got, err := trie.Decode(input); got != want || err != nil {
			t.Errorf("after %d bytes, got %d bytes, %v; want %d bytes ending in %q",
				count, len(got), err, len(want), "\U0010ffff ?")
		}

		if got, err := trie.Decode(input + " !"); got != "" || !errors.Is(err, ErrUnexpectedChar) {
			t.Errorf("late error after %d bytes returned %d bytes, %v", count, len(got), err)
		}
	}
}

// TestWalk checks that malformed symbols consume signals but leave delimiters and errors for Decode.
func TestWalk(t *testing.T) {
	t.Parallel()

	nodes := []Node{{Child: [2]int16{1, -1}}, {Val: 'E'}}
	for _, test := range []struct {
		input string
		end   int
		node  int16
	}{
		{" ", 0, rootIdx},
		{".", 1, 1},
		{"./", 1, 1},
		{"..-. /", 4, invalidIdx},
		{"--.!", 3, invalidIdx},
		{"--.", 3, invalidIdx},
	} {
		end, node := walk(nodes, test.input, 0)
		if end != test.end || node != test.node {
			t.Errorf("walk(%q) = (%d, %d), want (%d, %d)", test.input, end, node, test.end, test.node)
		}
	}
}

// TestEstimate checks that long runs and repeated separators do not inflate the estimate.
func TestEstimate(t *testing.T) {
	t.Parallel()

	const size = 1 << 20
	for _, input := range []string{strings.Repeat(".", size), strings.Repeat("/ ", size/2)} {
		if got := estimate(StaticTrie.Nodes, input); got != 0 {
			t.Errorf("estimated %d bytes for a run without symbol starts", got)
		}
	}

	got := estimate(StaticTrie.Nodes, strings.Repeat(" . /", size/4))
	if got < size/2 || got > size/2+size/16 {
		t.Errorf("estimated %d bytes for alternating symbols and breaks, want about %d", got, size/2)
	}
}
