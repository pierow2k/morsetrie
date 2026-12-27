// White-box tests for unexported functions in the morsetrie package.
package morsetrie

import (
	"errors"
	"strings"
	"testing"
)

// TestTrie_commit provides unit tests for commit, including specifically
// testing for the `if val == 0` condition.
func TestTrie_commit(t *testing.T) {
	t.Parallel()

	type fields struct {
		Nodes []Node
	}

	type args struct {
		curr int16
	}

	tests := []struct {
		name   string
		fields fields
		args   args
		want   string
	}{
		{
			name:   "root_node_no_output",
			fields: fields{Nodes: []Node{{Val: 0}}},
			args:   args{curr: rootIdx},
			want:   "",
		},
		{
			name:   "invalid_node_question_mark",
			fields: fields{Nodes: []Node{{Val: 0}}},
			args:   args{curr: invalidIdx},
			want:   "?",
		},
		{
			name: "valid_node_value",
			fields: fields{Nodes: []Node{
				{Val: 0},   // root
				{Val: 'A'}, // index 1
			}},
			args: args{curr: 1},
			want: "A",
		},
		{
			name: "node_with_zero_value_question_mark",
			fields: fields{Nodes: []Node{
				{Val: 0}, // root
				{Val: 0}, // index 1, no value
			}},
			args: args{curr: 1},
			want: "?",
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			trie := &Trie{
				Nodes: testCase.fields.Nodes,
			}

			var builder strings.Builder
			trie.commit(&builder, testCase.args.curr)

			if got := builder.String(); got != testCase.want {
				t.Errorf("commit() = %q, want %q", got, testCase.want)
			}
		})
	}
}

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
