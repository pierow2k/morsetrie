// Fuzz tests for the public API of the morsetrie package.
package morsetrie_test

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/pierow2k/morsetrie"
)

// FuzzDecode performs fuzz testing for the Decode method.
func FuzzDecode(f *testing.F) {
	f.Add(".... . .-.. .-.. --- / .-- --- .-. .-.. -..")
	f.Add("-- --- .-. ... . - .-. .. .")
	f.Add("Abracadabra - Plain text should fail.")
	f.Add("")
	f.Add("       ")
	f.Add("///")
	f.Add("// /.-")

	trie := morsetrie.StaticTrie

	f.Fuzz(func(t *testing.T, input string) {
		got, err := trie.Decode(input)

		if !utf8.ValidString(got) || (err != nil && got != "") {
			t.Fatalf("Decode(%q) returned invalid output %q, %v", input, got, err)
		}

		// Check if input contains invalid characters.
		isValid := true

		for _, r := range input {
			if !strings.ContainsRune(".- / \t\n\r", r) {
				isValid = false

				break
			}
		}

		if isValid && err != nil {
			t.Errorf("Decode(%q) unexpected error: %v", input, err)
		} else if !isValid && !errors.Is(err, morsetrie.ErrUnexpectedChar) {
			t.Errorf("Decode(%q) expected ErrUnexpectedChar, got %v", input, err)
		}
	})
}

// FuzzCustomTrie varies both the node data and the signals that traverse it.
func FuzzCustomTrie(f *testing.F) {
	f.Add(int16(1), int16(-1), 'E', ". -. .")
	f.Add(int16(0), int16(2), rune(-1), ". -- / -")
	f.Add(int16(1), int16(-3), rune(0xd800), "... / -")

	f.Fuzz(func(t *testing.T, dot, dash int16, val rune, input string) {
		trie := morsetrie.Trie{Nodes: []morsetrie.Node{
			{Child: [2]int16{dot, dash}},
			{Val: val, Child: [2]int16{dash, dot}},
		}}

		got, err := trie.Decode(input)
		if !utf8.ValidString(got) || (err != nil && got != "") {
			t.Fatalf("Decode(%q) returned invalid output %q, %v", input, got, err)
		}
	})
}
