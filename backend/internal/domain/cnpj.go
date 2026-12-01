package domain

import "strings"

// OnlyDigits strips formatting such as "12.345.678/0001-95".
func OnlyDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidCNPJ checks length and both check digits, per Receita Federal rules.
// Expects digits only; call OnlyDigits first.
func ValidCNPJ(cnpj string) bool {
	if len(cnpj) != 14 {
		return false
	}
	allSame := true
	for i := 1; i < 14; i++ {
		if cnpj[i] != cnpj[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}

	digit := func(base string, weights []int) byte {
		sum := 0
		for i, w := range weights {
			sum += int(base[i]-'0') * w
		}
		rest := sum % 11
		if rest < 2 {
			return '0'
		}
		return byte(11-rest) + '0'
	}

	first := digit(cnpj[:12], []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	second := digit(cnpj[:13], []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	return cnpj[12] == first && cnpj[13] == second
}
