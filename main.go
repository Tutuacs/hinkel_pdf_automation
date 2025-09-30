package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Tutuacs/hinkel_line_automation/pkg/pdf"
	pkg "github.com/Tutuacs/hinkel_line_automation/pkg/reader"
)

// extractMonthYear extrai mês e ano do nome do arquivo usando o padrão ' 00-0000 '
func extractMonthYear(filename string) (int, int, error) {
	// Padrão: espaço + dois dígitos + hífen + quatro dígitos + espaço
	// Exemplo: " 03-2024 "
	pattern := ` (\d{2})-(\d{4}) `
	re := regexp.MustCompile(pattern)

	matches := re.FindStringSubmatch(filename)
	if len(matches) != 3 {
		return 0, 0, fmt.Errorf("padrão de data não encontrado no filename: %s", filename)
	}

	month, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, 0, fmt.Errorf("erro ao converter mês: %w", err)
	}

	year, err := strconv.Atoi(matches[2])
	if err != nil {
		return 0, 0, fmt.Errorf("erro ao converter ano: %w", err)
	}

	// Validar mês (1-12)
	if month < 1 || month > 12 {
		return 0, 0, fmt.Errorf("mês inválido: %d", month)
	}

	return month, year, nil
}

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

	header, lines, err := pkg.Read(pdfPath)
	if err != nil {
		// fmt.Println("Error reading PDF:", err)
		return
	}

	filename := strings.Split(pdfPath, ".")[0]

	doc, err := pdf.GenerateInvoice(header, lines, filename)
	if err != nil {
		// fmt.Println("Error generating PDF:", err)
		log.Fatal(err)
	}

	// Tentar extrair mês e ano do nome do arquivo
	month, year, err := extractMonthYear(filename)
	if err != nil {
		// Se não conseguir extrair, usar data atual como fallback
		fmt.Printf("Aviso: %v. Usando data atual.\n", err)
		currentTime := time.Now()
		year, month = currentTime.Year(), int(currentTime.Month())
	}

	finalPath := fmt.Sprintf("./%d/%02d/%s", year, month, filename)

	err = os.MkdirAll(finalPath, os.ModePerm)
	if err != nil {
		// fmt.Println("Error creating directories:", err)
		log.Fatal(err)
	}

	err = os.Rename(pdfPath, path.Join(finalPath, "pdf-base.pdf"))
	if err != nil {
		log.Fatal(err)
	}

	err = doc.Save(fmt.Sprintf("%s/%s.pdf", finalPath, filename))
	if err != nil {
		log.Fatal(err)
	}

}
