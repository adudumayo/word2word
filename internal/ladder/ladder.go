package ladder

func OneLetterApart(src, dest string) bool {
	srcRunes := []rune(src)
	destRunes := []rune(dest)
	diffCount := 0

	if len(srcRunes) != len(destRunes) {
		return false
	}

	for i := 0; i < len(srcRunes); i++ {
		if srcRunes[i] != destRunes[i] {
			diffCount++
		}

		if diffCount > 1 {
			return false
		}
	}

	if diffCount == 0 {
		return false
	}

	return true
}
