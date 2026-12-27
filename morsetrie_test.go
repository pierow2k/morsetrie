// Black-box tests for exported functions in the morsetrie package.
package morsetrie_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/pierow2k/morsetrie"
)

// TestDecode tests the package-level decode function for each
// character that is supported by the static trie.
func TestDecode(t *testing.T) {
	t.Parallel()

	morseCode := `.- / -... / -.-. / -.. / . / ..-.. / ..-. / --. / .... / ` +
		`.. / .--- / -.- / .-.. / -- / -. / --- / .--. / --.- / .-. / ... / - / ` +
		`..- / ...- / .-- / -..- / -.-- / --.. / ----- / .---- / ..--- / ...-- / ` +
		`....- / ..... / -.... / --... / ---.. / ----. / .-.-.- / --..-- / ` +
		`---... / ..--.. / .----. / -....- / -..-. / -.--. / -.--.- / .-..-. / ` +
		`-...- / .-.-. / .--.-.`

	want := "A B C D E É F G H I J K L M N O P Q R S T U V W X Y Z " +
		"0 1 2 3 4 5 6 7 8 9 . , : ? ’ – / ( ) \" = + @"

	result, _ := morsetrie.Decode(morseCode)
	if result != want {
		t.Errorf("TestDecode() = %v, want %v", result, want)
	}
}

// TestTrie_Decode provides unit tests for the Decode method.
func TestTrie_Decode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		morseCode string
		want      string
		wantErr   bool
	}{
		{
			name:      "SOS",
			morseCode: "... --- ...",
			want:      "SOS",
			wantErr:   false,
		},
		{
			name:      "Hello World",
			morseCode: ".... . .-.. .-.. --- / .-- --- .-. .-.. -..",
			want:      "HELLO WORLD",
			wantErr:   false,
		},
		{
			name:      "Unknown Morse Code Sequence",
			morseCode: "........",
			want:      "?",
			wantErr:   false,
		},
		{
			name:      "Invalid Input",
			morseCode: "abcd",
			want:      "",
			wantErr:   true,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			trie := morsetrie.StaticTrie

			got, gotErr := trie.Decode(testCase.morseCode)
			if gotErr != nil {
				if !testCase.wantErr {
					t.Errorf("Decode() failed: %v", gotErr)
				}

				return
			}

			if testCase.wantErr {
				t.Fatal("Decode() succeeded unexpectedly")
			}

			if got != testCase.want {
				t.Errorf("Decode() = %v, want %v", got, testCase.want)
			}
		})
	}
}

// TestMalformedTrie checks that a bad edge affects only the current symbol.
func TestMalformedTrie(t *testing.T) {
	t.Parallel()

	for _, trie := range []*morsetrie.Trie{nil, {}} {
		if got, err := trie.Decode(". -"); got != "??" || err != nil {
			t.Errorf("empty trie returned %q, %v", got, err)
		}
	}

	for _, child := range []int16{-32768, -3, -2, -1, 0, 2, 32767} {
		trie := &morsetrie.Trie{Nodes: []morsetrie.Node{
			{Child: [2]int16{1, child}}, {Val: 'E'},
		}}
		if got, err := trie.Decode("- -. ."); got != "??E" || err != nil {
			t.Errorf("dash child %d returned %q, %v", child, got, err)
		}
	}
}

// TestInvalidRune verifies that malformed values cannot produce invalid text.
func TestInvalidRune(t *testing.T) {
	t.Parallel()

	for _, val := range []rune{-1, 0, 0xd800, 0xdfff, 0x110000} {
		trie := &morsetrie.Trie{Nodes: []morsetrie.Node{{Child: [2]int16{1, 2}}, {Val: val}, {Val: 'É'}}}
		if got, err := trie.Decode(". -"); got != "?É" || err != nil {
			t.Errorf("value %U returned %q, %v", val, got, err)
		}
	}
}

// TestClone exercises independent edits while the package reads StaticTrie.
func TestClone(t *testing.T) {
	t.Parallel()

	var empty *morsetrie.Trie
	if empty.Clone() != nil {
		t.Fatal("nil clone should be nil")
	}

	custom := morsetrie.StaticTrie.Clone()

	done := make(chan struct{})
	go func() {
		defer close(done)

		custom.Nodes[custom.Nodes[0].Child[0]].Val = 'X'
	}()

	if got, err := morsetrie.Decode("."); got != "E" || err != nil {
		t.Errorf("original returned %q, %v", got, err)
	}

	<-done

	if got, err := custom.Decode("."); got != "X" || err != nil {
		t.Errorf("clone returned %q, %v", got, err)
	}

	if got, err := morsetrie.Decode("."); got != "E" || err != nil {
		t.Errorf("original after edit returned %q, %v", got, err)
	}
}

// TestLargeDecode covers growth beyond the initial capacity and tiny outputs.
func TestLargeDecode(t *testing.T) {
	t.Parallel()

	const count = 1 << 16
	for input, want := range map[string]string{
		strings.Repeat(". ", count): strings.Repeat("E", count),
		strings.Repeat(".", count):  "?",
	} {
		if got, err := morsetrie.Decode(input); got != want || err != nil {
			t.Errorf("Decode returned %d bytes, %v; expected %d bytes", len(got), err, len(want))
		}
	}
}

// TestUnexpectedChar checks the diagnostic and discarding of partial output.
func TestUnexpectedChar(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]string{
		". !": "!", ". é": "é", ". 🐈": "🐈", ". \xff": "\"\\xff\"", ". \xe2\x82": "\"\\xe2\"", ". �": "�",
	} {
		got, err := morsetrie.Decode(input)
		if got != "" || !errors.Is(err, morsetrie.ErrUnexpectedChar) ||
			err.Error() != morsetrie.ErrUnexpectedChar.Error()+": "+want {
			t.Errorf("Decode(%q) returned %q, %v", input, got, err)
		}
	}
}

// TestWordSeparators documents slash handling at symbol boundaries.
func TestWordSeparators(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]string{
		" / / ":             "",
		"/./":               "E ",
		".//-":              "E T",
		". / \t/\n / - / /": "E T ",
		"........//.":       "? E",
	} {
		if got, err := morsetrie.Decode(input); got != want || err != nil {
			t.Errorf("Decode(%q) returned %q, %v; want %q", input, got, err, want)
		}
	}
}

// TestSymbolBoundaries distinguishes unfinished prefixes from missing edges.
func TestSymbolBoundaries(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]string{
		"":                 "",
		" \t\r\n ":         "",
		"\r.\t-\r.\n-\r\n": "ETET",
		".-\r\n\t   .":     "AE",
		"---.":             "?",
		"---. ---..":       "?8",
		"---./---..":       "? 8",
		". ........ .":     "E?E",
	} {
		if got, err := morsetrie.Decode(input); got != want || err != nil {
			t.Errorf("Decode(%q) returned %q, %v; want %q", input, got, err, want)
		}
	}
}

// TestChildIndexLimit checks the last reachable index without narrowing the node count.
func TestChildIndexLimit(t *testing.T) {
	t.Parallel()

	trie := morsetrie.Trie{Nodes: make([]morsetrie.Node, math.MaxInt16+1)}
	trie.Nodes[0].Child = [2]int16{math.MaxInt16, 1}
	trie.Nodes[1].Val = 'T'
	trie.Nodes[math.MaxInt16] = morsetrie.Node{Val: 'E', Child: [2]int16{0, -3}}

	if got, err := trie.Decode(". ..- .-. -"); got != "E??T" || err != nil {
		t.Errorf("full trie returned %q, %v; want E??T", got, err)
	}

	trie.Nodes = trie.Nodes[:math.MaxInt16]
	if got, err := trie.Decode(". -"); got != "?T" || err != nil {
		t.Errorf("truncated trie returned %q, %v; want ?T", got, err)
	}
}

// TestStaticTrieReplacement runs serially because it replaces the package default.
func TestStaticTrieReplacement(t *testing.T) { //nolint:paralleltest // Replaces the shared default.
	original := morsetrie.StaticTrie

	t.Cleanup(func() { morsetrie.StaticTrie = original })

	morsetrie.StaticTrie = &morsetrie.Trie{Nodes: []morsetrie.Node{
		{Child: [2]int16{1, 2}},
		{Val: 'X'},
		{Val: 'Y'},
	}}
	snapshot := morsetrie.StaticTrie.Clone()

	if got, err := morsetrie.Decode(". -"); got != "XY" || err != nil {
		t.Fatalf("replacement returned %q, %v; want XY", got, err)
	}

	morsetrie.StaticTrie.Nodes[0].Child = [2]int16{2, 1}

	if got, err := morsetrie.Decode(". -"); got != "YX" || err != nil {
		t.Errorf("edited default returned %q, %v; want YX", got, err)
	}

	if got, err := snapshot.Decode(". -"); got != "XY" || err != nil {
		t.Errorf("snapshot returned %q, %v; want XY", got, err)
	}
}

// TestUnsupportedDelimiters protects the decoder's four-character whitespace set.
func TestUnsupportedDelimiters(t *testing.T) {
	t.Parallel()

	for _, separator := range []string{"\x00", "\v", "\f", "\u00a0", "\u2003", "\u2028"} {
		input := ". / -" + separator + "."
		if got, err := morsetrie.Decode(input); got != "" || !errors.Is(err, morsetrie.ErrUnexpectedChar) {
			t.Errorf("Decode(%q) returned %q, %v; want empty output and ErrUnexpectedChar", input, got, err)
		}
	}
}

// TestLargeDecodeAllocations runs serially because AllocsPerRun changes GOMAXPROCS.
func TestLargeDecodeAllocations(t *testing.T) { //nolint:paralleltest // AllocsPerRun requires serial execution.
	const size = 1 << 17
	for _, test := range []struct {
		name, input, want string
		limit             float64
	}{
		{"dense", strings.Repeat(". ", size/2), strings.Repeat("E", size/2), 3},
		{"unicode", strings.Repeat("..-.. ", size/6), strings.Repeat("É", size/6), 3},
		{"punctuation", strings.Repeat("-....- ", size/7), strings.Repeat("–", size/7), 3},
		{"sparse", strings.Repeat(".", size), "?", 1},
		{"prefix", strings.Repeat(". ", 5000) + strings.Repeat(".", size-10000), strings.Repeat("E", 5000) + "?", 3},
	} {
		got, err := morsetrie.Decode(test.input)
		if got != test.want || err != nil {
			t.Errorf("%s returned %d bytes, %v; want %d bytes", test.name, len(got), err, len(test.want))
		}

		allocs := testing.AllocsPerRun(3, func() { _, _ = morsetrie.Decode(test.input) })
		if allocs > test.limit {
			t.Errorf("%s used %.0f allocations, want at most %.0f", test.name, allocs, test.limit)
		}
	}
}
