package domain

import (
	"strings"
	"unicode/utf8"
)

type Delegation struct {
	Protocol  int    `json:"protocol"`
	Action    string `json:"action"`
	Operation string `json:"operation"`
	Session   string `json:"session"`
	Binding   string `json:"binding"`
	Expires   int64  `json:"expires"`
	Deadline  int64  `json:"deadline"`
	Message   string `json:"message"`
}

func ValidText(s string, limit int) bool {
	return len(s) <= limit && utf8.ValidString(s) && strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0)
}
