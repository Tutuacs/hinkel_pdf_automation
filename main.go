package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"strings"
	"time"

	"github.com/Tutuacs/hinkel_line_automation/pkg/pdf"
	pkg "github.com/Tutuacs/hinkel_line_automation/pkg/reader"
)

func main() {

	files, err := os.ReadDir(".")
	if err != nil {
		panic(err)
	}

	var csvPath string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".txt") {
			csvPath = path.Join(".", file.Name())
			break
		}
	}

	if csvPath == "" {
		return
	}

	lines, err := pkg.Read(csvPath)
	if err != nil {
		return
	}

	filename := strings.Split(csvPath, ".")[0]

	doc, err := pdf.GenerateInvoice(lines, filename)
	if err != nil {
		log.Fatal(err)
	}

	year, month := time.Now().Year(), time.Now().Month()

	finalPath := fmt.Sprintf("./%d/%02d/%s", year, month, filename)

	err = os.MkdirAll(finalPath, os.ModePerm)
	if err != nil {
		log.Fatal(err)
	}

	err = doc.Save(fmt.Sprintf("%s/%s.pdf", finalPath, filename))
	if err != nil {
		log.Fatal(err)
	}

	newCsvPath := path.Join(finalPath, path.Base(csvPath))
	err = os.Rename(csvPath, newCsvPath)
	if err != nil {
		log.Fatal(err)
	}

}
