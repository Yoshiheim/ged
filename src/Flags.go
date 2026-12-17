package src

import "flag"

var Path = flag.String("path", ".", "Path of a file")
var Command = flag.String("command", "", "Is a commandss")
var IsEditorMode = flag.String("editor_mode", "no", "Need do you want open this app as editor")
var IsBigStringMode = flag.String("big_string_mode", "no", "Makes big strings")

func ReadFlags() {
	flag.Parse()
}
