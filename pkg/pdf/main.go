package pdf

import (
	"strings"

	"github.com/Tutuacs/hinkel_line_automation/types"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"
)

// GenerateInvoice creates the PDF based on provided CSV lines.
func GenerateInvoice(header types.CsvHeader, data []types.CsvLine, file_name string) (core.Document, error) {
	cfg := BuildConfig()
	mrt := maroto.New(cfg)
	m := maroto.NewMetricsDecorator(mrt)

	if err := m.RegisterHeader(PageHeader(header, file_name)...); err != nil {
		return nil, err
	}

	for idx, line := range data {
		if idx < len(data)-1 && len(data[idx+1].Conta) > 4 {
			addCsvLineRow(m, line)
		}
	}
	addCsvLineTotal(m, data[len(data)-1])

	return m.Generate()
}

func addCsvLineRow(m core.Maroto, line types.CsvLine) {
	cols := []core.Col{
		text.NewCol(3, line.Conta+" - "+line.Descricao, cellDescription()),
		text.NewCol(1, line.SaldoAnterior, cellTextForValue(line.SaldoAnterior)),
		text.NewCol(2, line.ValDebito, cellTextForValue(line.ValDebito)),
		text.NewCol(2, line.ValCredito, cellTextForValue(line.ValCredito)),
		text.NewCol(2, line.SaldoPeriodo, cellTextForValue(line.SaldoPeriodo)),
		text.NewCol(2, line.SaldoAtual, cellTextForValue(line.SaldoAtual)),
	}

	var rowStyle *props.Cell
	if len(strings.TrimSpace(line.Conta)) > 4 {
		rowStyle = &props.Cell{BackgroundColor: Gray()}
	}

	m.AddRow(4, cols...).WithStyle(rowStyle)
}

func addCsvLineTotal(m core.Maroto, line types.CsvLine) {
	cols := []core.Col{
		text.NewCol(2, "", cellText()),
		text.NewCol(1, line.Descricao, cellText()),
		text.NewCol(1, line.SaldoAnterior, cellTextForValue(line.SaldoAnterior)),
		text.NewCol(2, line.ValDebito, cellTextForValue(line.ValDebito)),
		text.NewCol(2, line.ValCredito, cellTextForValue(line.ValCredito)),
		text.NewCol(2, line.SaldoPeriodo, cellTextForValue(line.SaldoPeriodo)),
		text.NewCol(2, line.SaldoAtual, cellTextForValue(line.SaldoAtual)),
	}

	var rowStyle *props.Cell
	if len(strings.TrimSpace(line.Conta)) > 4 {
		rowStyle = &props.Cell{BackgroundColor: Gray()}
	}

	m.AddRow(4, cols...).WithStyle(rowStyle)
}

func cellDescription() props.Text {
	return props.Text{
		Size:   5,
		Top:    1,
		Bottom: 1,
		Align:  align.Left,
		Style:  fontstyle.Bold,
	}
}

func cellText() props.Text {
	return props.Text{
		Size:  6,
		Align: align.Center,
		Style: fontstyle.Normal,
	}
}

func cellTextBold() props.Text {
	return props.Text{
		Size:  6,
		Align: align.Center,
		Style: fontstyle.Bold,
	}
}

// cellTextForValue retorna cellText normal ou bold dependendo se contém 'D'
func cellTextForValue(value string) props.Text {
	if strings.Contains(value, "D") {
		return cellTextBold()
	}
	return cellText()
}
