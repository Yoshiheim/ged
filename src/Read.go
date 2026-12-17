package src

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

var RemovedStrings = []string{}

var Prefixses = []string{
	"o",
	"rep",
	"rm",
	"s",
	"repl",
}

var SwitchFunc = map[string]func(){

	"reverse": func() {
		CurrentText = ReverseString(CurrentText)
	},

	"delete": func() {
		if len(SelectedString) > 0 {
			CurrentText = strings.ReplaceAll(CurrentText, SelectedString, "")
		}
	},

	"back": func() {
		if len(RemovedStrings) >= 1 {
			CurrentText += RemovedStrings[len(RemovedStrings)-1]
		}
	},
	"sizemore": func() {
		if Offset > 20 {
			Offset = 20
		}
		Offset++
	},

	"sizeless": func() {
		if Offset <= 2 {
			Offset = 2
		}
		Offset--
	},

	"quit": func() { IsRunning = false },
	"save": func() {
		fmt.Println(CurrentText)
		f, err := os.OpenFile(Filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			log.Fatalln("open error:", err)
		}

		if _, err := f.WriteString(CurrentText); err != nil {
			log.Fatalln("write error:", err)
		}

		if err := f.Close(); err != nil {
			log.Fatalln("close error:", err)
		}

		IsRunning = false
	},
}

func ReverseString(s string) string {
	c := ""
	for s != "" {
		c += string(s[len(s)-1])
		s = s[:len(s)-1]
	}
	return c
}

func CheckPrefix(s string, prefix string) (bool, string) {
	prefix += ":"
	if strings.HasPrefix(s, prefix) {
		return true, s[len(prefix):]
	}
	return false, ""
}

func ReadText(v string) bool {
	f, ok := SwitchFunc[v]
	if ok {
		f()
		return true
	}
	// fmt.Println(DoubleCommand(v))
	for _, prefix := range Prefixses {
		// REMEBER:
		// var wtih name code: text after prefix.
		// var wtih name prefix.
		// and var wtih v is whole text.
		hasPrefix, code := CheckPrefix(v, prefix)
		if hasPrefix {
			switch prefix {
			case "s":
				SelectedString = code
				return true
			case "rep":
				for i := 0; i < 10; i++ {
					DoOpinion(code)
				}
				return true
			case "repl":
				if len(SelectedString) > 0 {
					CurrentText = strings.ReplaceAll(CurrentText, SelectedString, code)
				}
				SelectedString = ""
				return true
			case "o":
				//this open special tgs script(tgs means "text generator script"), this tgs script is your input
				script, err := os.ReadFile(code)
				if err != nil {
					return false
				}
				UseOpinion(string(script))
				return true

			case "rm":
				n, err := strconv.Atoi(code)

				if err != nil {
					return true
				} else {
					if n > len(CurrentText) {
						CurrentText = ""
					} else {
						CurrentText = CurrentText[:len(CurrentText)-(n)]
						RemovedStrings = append(RemovedStrings, CurrentText[len(CurrentText)-(n):])
					}
				}
				return true
			default:
				CurrentText += v
			}
		}
	}
	return false

}
