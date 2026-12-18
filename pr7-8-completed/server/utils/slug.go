package utils

import "strings"

// translit - транслитерация кириллицы для генерации slug'ов
var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "i", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

// Slugify - генерирует URL-friendly slug из названия товара:
// транслитерация кириллицы, строчные буквы/цифры и дефисы между словами
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))

	var (
		sb       strings.Builder
		lastDash bool
	)
	for _, r := range s {
		if rep, ok := translit[r]; ok {
			sb.WriteString(rep)
			lastDash = false
			continue
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			sb.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				sb.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(sb.String(), "-")
}
