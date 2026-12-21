package practice

import "testing"

func TestDiffLines(t *testing.T) {
	for _, c := range [][3]string{
		{"a\nb\nc\n", "a\nb\nc\n", "  ...\n"},
		{"", "a\n", "+ a\n"},
		{"a\n", "", "- a\n"},
		{"a\nb\n", "b\na\n", "- a\n  b\n+ a\n"},
		{"a\n", "a", "- a\n+ a (no line feed at the end)\n"},
		{"1\n2\n3\n4\n5\n6\n7\n8\n9\n", "1\nx\n3\n4\n5\n6\n7\ny\n9\n", "  1\n- 2\n+ x\n  3\n  4\n  5\n  6\n  7\n- 8\n+ y\n  9\n"},
	} {
		if got := diffLines(c[0], c[1]); got != c[2] {
			t.Errorf("%q to %q:\n%s\nwant:\n%s", c[0], c[1], got, c[2])
		}
	}
}
