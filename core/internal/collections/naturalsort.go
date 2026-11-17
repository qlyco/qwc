package collections

import (
	"cmp"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

func compareNatural(left string, right string) int {
	leftRest := left
	rightRest := right

	for leftRest != "" && rightRest != "" {
		if !isDigit(leftRest[0]) || !isDigit(rightRest[0]) {
			if leftRest[0] != rightRest[0] {
				return cmp.Compare(leftRest[0], rightRest[0])
			}

			leftRest = leftRest[1:]
			rightRest = rightRest[1:]
			continue
		}

		leftDigits := leadingDigits(leftRest)
		rightDigits := leadingDigits(rightRest)
		order := compareNumbers(leftDigits, rightDigits)

		if order != 0 {
			return order
		}

		leftRest = leftRest[len(leftDigits):]
		rightRest = rightRest[len(rightDigits):]
	}

	if len(leftRest) != len(rightRest) {
		return cmp.Compare(len(leftRest), len(rightRest))
	}

	return strings.Compare(left, right)
}

func compareNumbers(left string, right string) int {
	left = strings.TrimLeft(left, resources.ZeroDigitMarker)
	right = strings.TrimLeft(right, resources.ZeroDigitMarker)

	if len(left) != len(right) {
		return cmp.Compare(len(left), len(right))
	}

	return strings.Compare(left, right)
}

func isDigit(character byte) bool {
	return character >= '0' && character <= '9'
}

func leadingDigits(text string) string {
	end := strings.IndexFunc(text, func(character rune) bool {
		return character < '0' || character > '9'
	})

	if end < 0 {
		return text
	}

	return text[:end]
}
