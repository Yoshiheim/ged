package src

import (
	"fmt"
	"strings"
)

func RepeatEveryChar(s string) string {
	str := &strings.Builder{}
	for _, v := range s {
		str.WriteString(strings.Repeat(string(v), Offset/2))
	}
	return str.String()
}

func StringWithBiggerChars(name string, count int) string {
	buf := []string{}
	for _, v := range strings.Split(name, "\n") {
		str := ""
		for _, vv := range v {
			if vv >= '0' && vv < '9' {
				str += strings.Repeat(string(vv), count)
			} else {
				str += strings.Repeat(string(vv), count/2)
			}
		}
		buf = append(buf, strings.Repeat(str+"\n", count))
	}
	return strings.Join(buf, "")
}

func PrintBigStrings() {
	if Offset <= 0 {
		return
	}
	for _, v := range strings.Split(CurrentText, "\n") {
		fmt.Println(strings.ReplaceAll(StringWithBiggerChars(v, Offset), RepeatEveryChar(SelectedString), ColorString(RepeatEveryChar(SelectedString), 2)))

		// time.Sleep(10 * time.Millisecond)
	}
}
