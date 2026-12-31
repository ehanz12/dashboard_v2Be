package services

import (
	"math"
	"strconv"
	"strings"
)

// formatRupiah memformat angka menjadi "1.234.567" (tanpa prefix Rp).
func formatRupiah(value float64) string {
	rounded := int64(math.Round(value))
	negative := rounded < 0
	if negative {
		rounded = -rounded
	}

	digits := strconv.FormatInt(rounded, 10)
	var b strings.Builder
	if negative {
		b.WriteByte('-')
	}

	first := len(digits) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(digits[:first])
	for i := first; i < len(digits); i += 3 {
		b.WriteByte('.')
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}
