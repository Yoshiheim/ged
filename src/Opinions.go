package src

import (
	"strings"
)

func UseOpinion(s string) {
	op := strings.Split(s, "|")
	for _, v := range op {
		DoOpinion(strings.ReplaceAll(v, "\n", ""))
	}
}

func DoOpinion(v string) {
	if !ReadText(v) {
		CurrentText += v
	}
}
