package _04

type barcode struct {
	input string
}

func newBarcode(input string) barcode {
	return barcode{input: input}
}

func (b barcode) minInstruction() int {
	src := b.input
	for i := 0; i < len(src); i++ {
		sub := src[:i+1]
		if repeat(src, sub) {
			return i + 1
		}
	}
	return -1
}

func repeat(input string, sub string) bool {
	s := input[len(sub):]
	i, j := 0, 0
	for {
		if s == "" {
			return true
		}
		if s[i] != sub[j] && s[i] != '?' && sub[j] != '?' {
			return false
		}
		if sub[j] == '?' { // lock for the rest of the pattern
			sub = sub[:j] + string(s[i]) + sub[j+1:]
		}
		s = s[1:]
		j = (j + 1) % len(sub)
	}
}
