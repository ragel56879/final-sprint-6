package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
	"strings"
)

const alphabet = "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ"

func Convert(s string) (res string) {
	if strings.ContainsAny(s, "-.") {
		res = morse.ToText(s)
	} else if strings.ContainsAny(s, alphabet) {
		res = morse.ToMorse(s)
	} else {
		return ""
	}
	return res
}
