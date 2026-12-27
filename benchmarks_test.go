// Benchmarks for the public API of the morsetrie package.
package morsetrie_test

import (
	"strings"
	"testing"

	"github.com/pierow2k/morsetrie"
)

var trieSink *morsetrie.Trie

// BenchmarkDecode measures the performance of the Decode function.
func BenchmarkDecode(b *testing.B) {
	// Input is a Morse encoding of the text:
	// "THE QUICK BROWN FOOX JUMPS OVER THE LAZY DOG 0123456789"
	const input = `- .... . / --.- ..- .. -.-. -.- / -... .-. --- .-- -. / ` +
		`..-. --- -..-. --- -..- / .--- ..- -- .--. ... / --- ...- . .-. / ` +
		`- .... . / .-.. .- --.. -.-- / -.. --- --. / ----- .---- ..--- ` +
		`...-- ....- ..... -.... --... ---.. ----.`

	for b.Loop() {
		out, _ := morsetrie.Decode(input)
		_ = out
	}
}

// BenchmarkLoadStaticTrie measures the performance of loading the static
// trie.
func BenchmarkLoadStaticTrie(b *testing.B) {
	for b.Loop() {
		trieSink = morsetrie.StaticTrie
	}
}

// BenchmarkLargeDecode compares allocation costs for different output sizes.
func BenchmarkLargeDecode(b *testing.B) {
	const size = 1 << 20
	for _, testCase := range []struct{ name, input string }{
		{"dense", strings.Repeat(". ", size/2)},
		{"words", strings.Repeat("... --- ... / ", size/14)},
		{"prefix", strings.Repeat(". ", 5000) + strings.Repeat(".", size-10000)},
		{"unicode", strings.Repeat("..-.. ", size/6)},
		{"punctuation", strings.Repeat("-....- ", size/7)},
		{"slashes", strings.Repeat("./", size/2)},
		{"padding", strings.Repeat(" ", size-2) + ". "},
		{"mixed", strings.Repeat(". - .- -... .. - .- .. . . / ", size/29)},
		{"sparse", strings.Repeat(".", size)},
		{"rejected", "!" + strings.Repeat(".", size-1)},
	} {
		b.Run(testCase.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				_, _ = morsetrie.Decode(testCase.input)
			}
		})
	}
}
