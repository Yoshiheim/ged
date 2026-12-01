package main

import (
	"ged/src"
	"log"
	"os"
)

const Offset = 25

func GEDInit() {
	// cursor := 2
	if len(os.Args) >= 2 {
		src.Filename = os.Args[1]
	} else {
		src.Filename = "index.txt"
	}
	f, err := os.ReadFile(src.Filename)
	if err != nil {
		log.Fatalln(err)
	}
	if err != nil {
		log.Fatalln(err)
	}
	src.CurrentText = string(f)
	for src.IsRunning {
		src.PrintItAndSaveFile()
		src.UseOpinion(src.ReadInput())
	}
}

func main() {
	GEDInit()
}
