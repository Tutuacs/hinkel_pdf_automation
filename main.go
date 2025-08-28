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
		// fmt.Println("Error reading directory:", err)
		panic(err)
	}

	var pdfPath string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".pdf") {
			pdfPath = path.Join(".", file.Name())
			break
		}
	}

	if pdfPath == "" {
		// fmt.Println("No PDF file found.")
		return
	}

	lines, err := pkg.Read(pdfPath)
	if err != nil {
		// fmt.Println("Error reading PDF:", err)
		return
	}

	filename := strings.Split(pdfPath, ".")[0]

	doc, err := pdf.GenerateInvoice(lines, filename)
	if err != nil {
		// fmt.Println("Error generating PDF:", err)
		log.Fatal(err)
	}

	year, month := time.Now().Year(), time.Now().Month()

	finalPath := fmt.Sprintf("./%d/%02d/%s", year, month, filename)

	err = os.MkdirAll(finalPath, os.ModePerm)
	if err != nil {
		// fmt.Println("Error creating directories:", err)
		log.Fatal(err)
	}

	// err = os.Rename(pdfPath, path.Join(finalPath, "pdf-base.pdf"))
	// if err != nil {
	// 	log.Fatal(err)
	// }

	err = doc.Save(fmt.Sprintf("%s/%s.pdf", finalPath, filename))
	if err != nil {
		// fmt.Println("Error saving PDF:", err)
		log.Fatal(err)
	}

}
