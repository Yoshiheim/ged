package main

import (
	"ged/src"
	"log"
	"os"
)

func GEDInit() {
	src.ReadFlags()

	src.Filename = *src.Path
	f, err := os.ReadFile(src.Filename)
	if err != nil {
		log.Fatalln(err)
	}

	src.CurrentText = string(f)

	if len(*src.Command) > 0 {
		src.UseOpinion(*src.Command)
		src.PrintItAndSaveFile()
	} else if *src.IsEditorMode == "yes" && *src.IsBigStringMode == "yes" {
		for src.IsRunning {
			src.PrintBigStrings()
			st := src.ReadInput()
			src.UseOpinion(st)
		}
	} else if *src.IsEditorMode == "yes" {
		for src.IsRunning {
			src.PrintItAndSaveFile()
			st := src.ReadInput()
			src.UseOpinion(st)
		}
	}
}

func main() {
	GEDInit()
}
