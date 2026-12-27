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
	// Allow for a four-byte rune followed by a word separator.
	symbolSpace = utf8.UTFMax + 1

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

// nodes supplies a root with no children for nil and empty tries.
func (t *Trie) nodes() []Node {
	if t == nil || len(t.Nodes) == 0 {
		return []Node{{}}
	}

	return t.Nodes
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

	inWord := false
	nodes := t.nodes()

	for offset := 0; offset < len(morseCode); {
		end, curr := walk(nodes, morseCode, offset)
		offset = end

		if curr != rootIdx {
			if needGrowth(&builder) {
				growOutput(&builder, nodes, morseCode[offset:])
			}

			value := symbol(nodes, curr)
			if value < utf8.RuneSelf {
				builder.WriteByte(byte(value)) //nolint:gosec
			} else {
				builder.WriteRune(value)
			}

			inWord = true
		}

		if offset == len(morseCode) {
			break
		}

		switch morseCode[offset] {
		case ' ', '\t', '\r', '\n':
		case '/':
			if inWord {
				builder.WriteByte(' ')

				inWord = false
			}
		default:
			return "", unexpectedChar(morseCode[offset:])
		}

		offset++
	}

	return builder.String(), nil
}

// walk returns the offset after a run of signals and its final node index.
func walk(nodes []Node, morseCode string, offset int) (int, int16) {
	curr := rootIdx

	for offset < len(morseCode) {
		// Dot and dash map to 0 and 1. Other bytes wrap or exceed 1.
		edge := '.' - morseCode[offset]
		if edge > 1 {
			break
		}

		curr = nodes[curr].Child[edge]

		offset++
		if curr <= 0 || int(curr) >= len(nodes) {
			return offset + skipSignals(morseCode[offset:]), invalidIdx
		}
	}

	return offset, curr
}

// needGrowth leaves small outputs to the builder's normal growth policy.
func needGrowth(b *strings.Builder) bool {
	return b.Cap()-b.Len() < symbolSpace && b.Len() >= maxInitialCapacity-utf8.UTFMax
}

// symbol substitutes '?' for missing paths and invalid node values.
func symbol(nodes []Node, curr int16) rune {
	if curr == invalidIdx {
		return '?'
	}

	v := nodes[curr].Val
	if v <= 0 || !utf8.ValidRune(v) {
		return '?'
	}

	return v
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

// skipSignals consumes the rest of an unknown symbol without traversing the trie.
func skipSignals(input string) int {
	for offset := range len(input) {
		if input[offset] != '.' && input[offset] != '-' {
			return offset
		}
	}

	return len(input)
}

// growOutput samples only on the first expansion. Later expansions handle
// multibyte output and changes in symbol density without another scan.
func growOutput(builder *strings.Builder, nodes []Node, remaining string) {
	extra := symbolSpace
	if builder.Cap() == maxInitialCapacity {
		extra += estimate(nodes, remaining)
	}

	builder.Grow(extra)
}

// estimate projects the decoded byte count from evenly spaced windows.
// Ignore partial symbols at window boundaries. A long run of dots or dashes
// should not look like a separate symbol in every window.
func estimate(nodes []Node, input string) int {
	const (
		window  = 256
		samples = 16
		budget  = window * samples
	)
	if len(input) < budget {
		return len(input)
	}

	stride := len(input) / samples
	count := 0

	for index := 1; index <= samples; index++ {
		end := index * stride
		sample := input[end-window : end]
		inWord := false

		for pos := skipSignals(sample); pos < len(sample); pos++ {
			end, curr := walk(nodes, sample, pos)
			if end == len(sample) {
				break
			}

			pos = end

			if curr != rootIdx {
				count += utf8.RuneLen(symbol(nodes, curr))
				inWord = true
			}

			if sample[pos] == '/' && inWord {
				count++
				inWord = false
			}
		}
	}

	const marginDivisor = 32 // About 3% for partial symbols.

	count += count / marginDivisor

	// Bound the reservation even if a custom mapping expands its input.
	return len(input) / budget * min(count, budget)
}
