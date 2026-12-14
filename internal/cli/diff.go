package cli

import "strings"

// maxDiff bounds the work of a comparison, in pairs of lines.
const maxDiff = 16_000_000

// nearby is how many unchanged lines are kept around a change.
const nearby = 3

// diffLines compares two texts by line. It marks a line that was taken out with
// -, one that was put in with +, and leaves out what is far from a change.
func diffLines(before, after string) string {
	a, b := lines(before), lines(after)
	var head, tail int
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}
	for tail < len(a)-head && tail < len(b)-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	x, y := a[head:len(a)-tail], b[head:len(b)-tail]

	type edit struct {
		mark byte
		text string
	}
	var edits []edit
	add := func(mark byte, text ...string) {
		for _, t := range text {
			edits = append(edits, edit{mark, t})
		}
	}
	add(' ', a[:head]...)
	if len(x)*len(y) > maxDiff {
		add('-', x...)
		add('+', y...)
	} else {
		// common[i][j] is the most lines that x[i:] and y[j:] share in order.
		common := make([][]int32, len(x)+1)
		for i := range common {
			common[i] = make([]int32, len(y)+1)
		}
		for i := len(x) - 1; i >= 0; i-- {
			for j := len(y) - 1; j >= 0; j-- {
				if x[i] == y[j] {
					common[i][j] = common[i+1][j+1] + 1
				} else {
					common[i][j] = max(common[i+1][j], common[i][j+1])
				}
			}
		}
		i, j := 0, 0
		for i < len(x) || j < len(y) {
			switch {
			case i < len(x) && j < len(y) && x[i] == y[j]:
				add(' ', x[i])
				i, j = i+1, j+1
			case j == len(y) || i < len(x) && common[i+1][j] >= common[i][j+1]:
				add('-', x[i])
				i++
			default:
				add('+', y[j])
				j++
			}
		}
	}
	add(' ', a[len(a)-tail:]...)

	near := make([]bool, len(edits))
	for i, e := range edits {
		if e.mark != ' ' {
			for k := max(0, i-nearby); k <= min(len(edits)-1, i+nearby); k++ {
				near[k] = true
			}
		}
	}
	var out strings.Builder
	skipped := false
	for i, e := range edits {
		if !near[i] {
			skipped = true
			continue
		}
		if skipped {
			out.WriteString("  ...\n")
			skipped = false
		}
		out.WriteString(string(e.mark) + " " + e.text + "\n")
	}
	if skipped {
		out.WriteString("  ...\n")
	}
	return out.String()
}

// lines splits a text, and says when it doesn't end in a line feed, so that a
// change to that shows.
func lines(s string) []string {
	if s == "" {
		return nil
	}
	out := strings.Split(s, "\n")
	if out[len(out)-1] == "" {
		return out[:len(out)-1]
	}
	out[len(out)-1] += " (no line feed at the end)"
	return out
}
