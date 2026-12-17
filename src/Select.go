package src

import (
	"fmt"
	"strings"
)

func SelectStr(s string, ss string) (buf string) {
	var idx = 0
	for _, v := range strings.Split(strings.ReplaceAll(CurrentText, "\t", " "), "\n") {
		for ii, vv := range v {
			idx++
			if ii == strings.Index(v, s) || ii == strings.Index(v, ss) {
				idx = ii
				buf += string(v) + "\n"
				fmt.Print(ColorString(string(vv), 1))
			} else {
				fmt.Print(string(vv))
			}
		}
		fmt.Println()
	}
	fmt.Println(buf)
	return buf
}
