package src

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadInput() string {
	scan := bufio.NewScanner(os.Stdin)
	if scan.Scan() {
		return scan.Text()
	}
	return ""
}

func PrintItAndSaveFile() {
	if Heigth <= 0 {
		Heigth = 1
	}
	str := strings.Repeat(" ", (80-len(Filename))/2) + "/" + Filename + "\n" + strings.Repeat("_", 80)
	if len(SelectedString) == 0 {
		fmt.Println(str + "\n" + CurrentText)
	} else {
		fmt.Println(strings.ReplaceAll(string(CurrentText), SelectedString, ColorString(SelectedString, 2)+ColorString("<-", 1)))
	}
}
