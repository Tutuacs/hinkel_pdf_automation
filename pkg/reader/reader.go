package pkg

import (
	"encoding/csv"
	"os"
	"strings"

	"github.com/Tutuacs/hinkel_line_automation/types"
)

func Read(path string) (list []types.CsvLine, err error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';'
	_, err = reader.Read()
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}

		var data types.CsvLine
		if len(record) >= 8 {
			if record[0] != "T" {
				data = types.CsvLine{
					Nivel:         record[0],
					Conta:         strings.SplitN(record[1], "-", 2)[0],
					Descricao:     strings.SplitN(record[1], "-", 2)[1],
					SaldoAnterior: record[2],
					ValDebito:     record[3],
					ValCredito:    record[4],
					SaldoPeriodo:  record[5],
					SaldoAtual:    record[6],
				}
			} else {
				data = types.CsvLine{
					Nivel:         record[0],
					Conta:         "",
					Descricao:     record[1],
					SaldoAnterior: record[2],
					ValDebito:     record[3],
					ValCredito:    record[4],
					SaldoPeriodo:  record[5],
					SaldoAtual:    record[6],
				}
			}
		}

		// Update left tab

		// if len(data.Conta) < 4 {
		// 	repeat := 4
		// 	if len(data.Conta) == 1 && ((data.Conta[0] >= 'A' && data.Conta[0] <= 'Z') || (data.Conta[0] >= 'a' && data.Conta[0] <= 'z')) {
		// 		repeat = 8
		// 	}

		// 	data.Conta = strings.Repeat(" ", repeat) + data.Conta
		// }

		if data.SaldoAnterior == "0" && data.ValDebito == "0" && data.ValCredito == "0" && data.SaldoPeriodo == "0" && data.SaldoAtual == "0" {
			continue
		}

		fix_values(&data)

		list = append(list, data)

	}

	return list, err

}

func fix_values(data *types.CsvLine) {
	parts := strings.Split(data.SaldoAnterior, ",")
	if len(parts) == 2 {
		if len(parts[1]) == 0 {
			data.SaldoAnterior += "00"
		} else if len(parts[1]) == 1 {
			data.SaldoAnterior += "0"
		} // if already two or more digits, do nothing
	} else if len(parts) == 1 {
		data.SaldoAnterior += ",00"
	}

	parts = strings.Split(data.ValDebito, ",")
	if len(parts) == 2 {
		if len(parts[1]) == 0 {
			data.ValDebito += "00"
		} else if len(parts[1]) == 1 {
			data.ValDebito += "0"
		} // if already two or more digits, do nothing
	} else if len(parts) == 1 {
		data.ValDebito += ",00"
	}

	parts = strings.Split(data.ValCredito, ",")
	if len(parts) == 2 {
		if len(parts[1]) == 0 {
			data.ValCredito += "00"
		} else if len(parts[1]) == 1 {
			data.ValCredito += "0"
		} // if already two or more digits, do nothing
	} else if len(parts) == 1 {
		data.ValCredito += ",00"
	}

	parts = strings.Split(data.SaldoPeriodo, ",")
	if len(parts) == 2 {
		if len(parts[1]) == 0 {
			data.SaldoPeriodo += "00"
		} else if len(parts[1]) == 1 {
			data.SaldoPeriodo += "0"
		} // if already two or more digits, do nothing
	} else if len(parts) == 1 {
		data.SaldoPeriodo += ",00"
	}

	parts = strings.Split(data.SaldoAtual, ",")
	if len(parts) == 2 {
		if len(parts[1]) == 0 {
			data.SaldoAtual += "00"
		} else if len(parts[1]) == 1 {
			data.SaldoAtual += "0"
		} // if already two or more digits, do nothing
	} else if len(parts) == 1 {
		data.SaldoAtual += ",00"
	}
}
