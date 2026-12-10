package main

import (
	"flag"
	"ged/src"
	"log"
	"os"
)

const Offset = 25

func GEDInit() {
	Path := flag.String("path", ".", "Path of a file")
	Command := flag.String("command", "", "Is a commandss")
	IsEditorMode := flag.String("editor_mode", "no", "Need do you want open this app as editor")
	flag.Parse()

	src.Filename = *Path
	f, err := os.ReadFile(src.Filename)
	if err != nil {
		log.Fatalln(err)
	}

	src.CurrentText = string(f)

	if len(*Command) > 0 {
		src.UseOpinion(*Command)
		src.PrintItAndSaveFile()
	} else if *IsEditorMode == "yes" {
		for src.IsRunning {
			src.PrintItAndSaveFile()
			src.UseOpinion(src.ReadInput())
		}
	}
}

func main() {
	GEDInit()
}
