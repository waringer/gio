// SPDX-License-Identifier: Unlicense OR MIT

package app

import "testing"

func TestIsTextRune(t *testing.T) {
	for _, r := range []rune{'a', ' ', ' ', ' ', '　', 'ü', '€', '😀'} {
		if !isTextRune(r) {
			t.Errorf("%U is not inserted", r)
		}
	}
	for _, r := range []rune{'\t', '\r', '\n', '\b', 0x1b, 0x7f} {
		if isTextRune(r) {
			t.Errorf("%U is inserted", r)
		}
	}
}
