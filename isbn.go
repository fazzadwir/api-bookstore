package main

import "strings"

// normalizeISBN membuang spasi dan tanda hubung, lalu memeriksa digit terakhirnya.
// Digit terakhir ISBN dihitung dari digit sebelumnya, jadi salah ketik satu angka langsung ketahuan.
func normalizeISBN(s string) (string, bool) {
	s = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(s))

	sum := 0
	for i, c := range s {
		digit := int(c - '0')
		if c == 'X' && len(s) == 10 && i == 9 { // hanya ISBN-10, di posisi terakhir: X = 10
			digit = 10
		} else if c < '0' || c > '9' {
			return "", false
		}
		if len(s) == 10 {
			sum += digit * (10 - i) // bobot 10, 9, 8, ... 1
		} else if i%2 == 0 {
			sum += digit // ISBN-13: bobot 1, 3, 1, 3, ...
		} else {
			sum += digit * 3
		}
	}

	switch len(s) {
	case 10:
		return s, sum%11 == 0
	case 13:
		return s, sum%10 == 0 && (strings.HasPrefix(s, "978") || strings.HasPrefix(s, "979"))
	}
	return "", false
}
