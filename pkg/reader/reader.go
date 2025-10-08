package pkg

import (
	"log"
	"strings"

	"github.com/Tutuacs/hinkel_line_automation/types"
	"github.com/ledongthuc/pdf"
)

func Read(path string) (header types.CsvHeader, list []types.CsvLine, err error) {
	content, err := readPdf(path)
	if err != nil {
		// fmt.Println("Error reading PDF:", err)
		log.Fatal(err)
	}

	lines := strings.Split(content, "\n")
	list = processLines(&header, lines)
	return
}

func processLines(header *types.CsvHeader, lines []string) (csvLines []types.CsvLine) {
	skipUntilNextPeriod := true

	i := 1
	for i < len(lines)-1 {
		if i >= len(lines) {
			break
		}
		line := lines[i]

		if header.NivelSelecionado == "" {
			// Se encontrar "Saldo Período" sem ter preenchido o header, definir padrões
			if strings.Contains(line, "Saldo Período") {
				// Definir valores padrão para campos não preenchidos
				if header.Empresa == "" {
					header.Empresa = "Empresa não informada"
				}
				if header.Revenda == "" {
					header.Revenda = "Revenda não informada"
				}
				if header.Relatorio == "" {
					header.Relatorio = "Relatório não informado"
				}
				if header.De_Ate == "" {
					header.De_Ate = "Período não informado"
				}
				if header.NivelSelecionado == "" {
					header.NivelSelecionado = "Nível não informado"
				}
				if header.DataGeracao == "" {
					header.DataGeracao = "Data não informada"
				}
				// Não incrementar i++ e não continuar, sair desta condição
			} else if strings.Contains(line, "Empresa:") {
				header.Empresa = line
				i++
				continue
			} else if strings.Contains(line, "Revenda:") {
				header.Revenda = line
				i++
				continue
			} else if strings.Contains(line, "Relatório:") {
				header.Relatorio = line
				i++
				continue
			} else if strings.Contains(line, "a ") && strings.Contains(line, "/") {
				header.De_Ate = line
				i++
				continue
			} else if strings.Contains(line, "Nivel Selecionado") {
				header.NivelSelecionado = line
				i++
				continue
			} else if strings.Contains(line, "Data:") {
				header.DataGeracao = line
				i++
				continue
			} else {
				i++
				continue
			}
		}

		if strings.Contains(line, "Linx Sistemas S/A") {
			skipUntilNextPeriod = true
			i++
			continue
		}

		if skipUntilNextPeriod {
			if strings.Contains(line, "Saldo Período") {
				skipUntilNextPeriod = false
			}
			i++
			continue
		}

		newLines, nextIndex := readLine(lines, i)
		csvLines = append(csvLines, newLines...)
		i = nextIndex + 1
		// return
	}

	// for _, line := range csvLines {
	// 	// fmt.Printf("Linha %d:\n", i)
	// 	fmt.Printf("  Conta: %s\n", line.Conta)
	// 	fmt.Printf("  Descrição: %s\n", line.Descricao)
	// 	fmt.Printf("  Saldo Anterior: %s\n", line.SaldoAnterior)
	// 	fmt.Printf("  Val Débito: %s\n", line.ValDebito)
	// 	fmt.Printf("  Val Crédito: %s\n", line.ValCredito)
	// 	fmt.Printf("  Saldo Período: %s\n", line.SaldoPeriodo)
	// 	fmt.Printf("  Saldo Atual: %s\n", line.SaldoAtual)
	// 	fmt.Println()
	// }

	return csvLines
}

func readLine(lines []string, start int) ([]types.CsvLine, int) {
	var csvLines []types.CsvLine

	// fmt.Println("_________ INICIO ______")

	// for i := 0; i <= 11; i++ {
	// 	fmt.Println(lines[start+i])
	// }

	// fmt.Println("_________ FIM _________")

	parts := strings.SplitN(lines[start], " - ", 2)

	var conta, descricao string

	if len(parts) == 2 {
		conta = parts[0]
		descricao = strings.TrimSpace(parts[1])
	} else {
		descricao = strings.TrimSpace(lines[start])
	}

	// Extrair os valores conforme a ordem apresentada
	valDebito := strings.TrimSpace(lines[start+1] + "" + lines[start+6])     // 0,00
	valCredito := strings.TrimSpace(lines[start+2] + "" + lines[start+7])    // 2.163.642,04
	saldoAnterior := strings.TrimSpace(lines[start+3] + "" + lines[start+5]) // 6.545.947,98
	saldoAtual := strings.TrimSpace(lines[start+4] + "" + lines[start+8])    // 8.709.590,02
	saldoPeriodo := strings.TrimSpace(lines[start+9] + "" + lines[start+10]) // 2.163.642,04 (posição 9 da sequência mostrada)

	new := types.CsvLine{
		Conta:         conta,
		Descricao:     descricao,
		SaldoAnterior: saldoAnterior,
		ValDebito:     valDebito,
		ValCredito:    valCredito,
		SaldoPeriodo:  saldoPeriodo,
		SaldoAtual:    saldoAtual,
	}
	// fmt.Printf("%+v\n", new)
	csvLines = append(csvLines, new)
	start += 10
	return csvLines, start
}

func readPdf(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		// fmt.Println("Error opening PDF:", err)
		return "", err
	}
	defer f.Close()

	var content strings.Builder
	totalPage := r.NumPage()

	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}

		text, err := p.GetPlainText(nil)
		if err != nil {
			// fmt.Println("Error getting plain text from PDF:", err)
			return "", err
		}
		content.WriteString(text + "\n")
	}

	return content.String(), nil
}
