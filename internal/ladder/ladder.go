package ladder

import (
				"unicode/utf8"
)

func OneLetterApart(src, dest string) bool {
	src_len := utf8.RuneCountInString(src)
	dest_len := utf8.RuneCountInString(dest)

	if src_len != dest_len {
		return false
	}

	return true
}
