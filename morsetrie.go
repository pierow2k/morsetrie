// Package morsetrie implements trie-based decoding for Morse code.
package morsetrie

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// decodeAllocDivisor estimates decoded text size (approx 1/3 of Morse input).
	decodeAllocDivisor = 3
	// Limit the buffer held by tiny results from long inputs.
	maxInitialCapacity = 4 << 10

	rootIdx    = int16(0)
	invalidIdx = int16(-2) // Represents traversing off the trie.
)

// ErrUnexpectedChar is returned when the Morse code string contains
// unsupported characters.
var ErrUnexpectedChar = errors.New("unexpected character in morse input")

// Node is a node in the decoding Trie.
type Node struct {
	// Val is the decoded rune. Zero and invalid runes decode as '?'.
	Val rune
	// Child stores indices for the next node.
	// Child[0] is the '.' edge; Child[1] is the '-' edge.
	// Use -1 for a missing edge. Zero points to the root and is also
	// treated as missing so omitted entries cannot restart a symbol.
	Child [2]int16
}

// Trie is a compact, array-backed Morse decode trie. Concurrent reads are
// safe. Synchronize changes to Nodes with all readers, including Clone.
type Trie struct {
	Nodes []Node
}

// Clone returns an independent copy of t, or nil if t is nil.
func (t *Trie) Clone() *Trie {
	if t == nil {
		return nil
	}

	return &Trie{Nodes: slices.Clone(t.Nodes)}
}

// advance returns the index of the child node for the given bit (0 for
// dot, 1 for dash).
// If the current path is already invalid, it stays invalid.
func (t *Trie) advance(curr int16, bit int) int16 {
	if curr == invalidIdx || t == nil || len(t.Nodes) == 0 {
		return invalidIdx
	}

	next := t.Nodes[curr].Child[bit]
	if next <= rootIdx || int(next) >= len(t.Nodes) {
		return invalidIdx
	}

	return next
}

// commit writes the character corresponding to the current node index to
// the builder.
// If the path was invalid or the node has no value, it writes '?'.
// If the current node is the root (meaning consecutive separators),
// nothing is written.
func (t *Trie) commit(builder *strings.Builder, curr int16) {
	if curr == rootIdx {
		return
	}

	// Grow full buffers geometrically once the output exceeds the initial cap.
	if builder.Len() >= maxInitialCapacity && builder.Len() == builder.Cap() {
		builder.Grow(1)
	}

	if curr == invalidIdx {
		builder.WriteByte('?')

		return
	}

	val := t.Nodes[curr].Val
	if val == 0 || !utf8.ValidRune(val) {
		builder.WriteByte('?')

		return
	}

	if val < utf8.RuneSelf {
		// Avoid WriteRune for ASCII values
		builder.WriteByte(byte(val)) //nolint:gosec
	} else {
		builder.WriteRune(val)
	}
}

// Decode converts a string of Morse code into its corresponding text
// representation.
// It interprets '.' and '-' as Morse signals and uses whitespace (space,
// tab, newline, carriage return) to delimit encoded characters. The
// first slash after a symbol emits one space, even at the end of input.
// Leading slashes and repeated slashes between symbols are ignored.
//
// If the input contains characters other than '.', '-', '/', or
// whitespace, Decode returns an empty string and ErrUnexpectedChar.
// Nil and empty tries treat all signals as unknown.
// Unknown Morse sequences are represented by '?' in the output.
func (t *Trie) Decode(morseCode string) (string, error) {
	var builder strings.Builder
	builder.Grow(min(len(morseCode)/decodeAllocDivisor, maxInitialCapacity))

	curr := rootIdx
	lastWasSpace := false

	for offset := range len(morseCode) {
		char := morseCode[offset]

		switch char {
		case '.':
			lastWasSpace = false
			curr = t.advance(curr, 0)
		case '-':
			lastWasSpace = false
			curr = t.advance(curr, 1)
		case ' ', '\t', '\n', '\r':
			t.commit(&builder, curr)
			curr = rootIdx
		case '/':
			t.commit(&builder, curr)
			curr = rootIdx
			// Commit word break if we aren't already spacing.
			if builder.Len() > 0 && !lastWasSpace {
				builder.WriteByte(' ')

				lastWasSpace = true
			}
		default:
			return "", unexpectedChar(morseCode[offset:])
		}
	}

	t.commit(&builder, curr)

	return builder.String(), nil
}

// unexpectedChar formats the first unsupported rune or malformed byte.
func unexpectedChar(input string) error {
	r, size := utf8.DecodeRuneInString(input)
	if r == utf8.RuneError && size == 1 {
		return fmt.Errorf("%w: %q", ErrUnexpectedChar, input[:1])
	}

	return fmt.Errorf("%w: %c", ErrUnexpectedChar, r)
}

// Decode provides a package-level decode function that uses the
// static trie to decode a string.
func Decode(morseCode string) (string, error) {
	return StaticTrie.Decode(morseCode)
}
