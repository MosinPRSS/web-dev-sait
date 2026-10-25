package test

import (
	"testing"

	"web_dev/utils"
)

func TestSlugify(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Пила циркулярная Stavr ПДЭ-235/2100", "pila-tsirkulyarnaya-stavr-pde-235-2100"},
		{"Инструменты", "instrumenty"},
		{"Краски и лаки", "kraski-i-laki"},
		{"Ёж в картонной коробке!", "ezh-v-kartonnoi-korobke"},
		{"  spaces   everywhere  ", "spaces-everywhere"},
		{"abc123-XYZ", "abc123-xyz"},
		{"!!!", ""},
		{"Модель №7", "model-7"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := utils.Slugify(tc.in); got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSlugifyUniqueForDifferentNames(t *testing.T) {
	a := utils.Slugify("Пила Stavr")
	b := utils.Slugify("Струбцина Grohe")
	if a == b {
		t.Errorf("different names should map to different slugs: %q", a)
	}
}
