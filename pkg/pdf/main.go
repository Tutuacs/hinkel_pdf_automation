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
func GenerateInvoice(data []types.CsvLine, file_name string) (core.Document, error) {
	cfg := BuildConfig()
	mrt := maroto.New(cfg)
	m := maroto.NewMetricsDecorator(mrt)

	if err := m.RegisterHeader(PageHeader(file_name)...); err != nil {
		return nil, err
	}

	// if err := m.RegisterFooter(PageFooter()); err != nil {
	// 	return nil, err
	// }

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
		text.NewCol(4, line.Conta+" - "+line.Descricao, cellDescription()),
		text.NewCol(2, line.SaldoAnterior, cellText()),
		text.NewCol(1, line.ValDebito, cellText()),
		text.NewCol(1, line.ValCredito, cellText()),
		text.NewCol(2, line.SaldoPeriodo, cellText()),
		text.NewCol(2, line.SaldoAtual, cellText()),
	}

	var rowStyle *props.Cell
	if len(strings.TrimSpace(line.Conta)) > 4 {
		rowStyle = &props.Cell{BackgroundColor: Gray()}
	}

	m.AddRow(4, cols...).WithStyle(rowStyle)
}

func addCsvLineTotal(m core.Maroto, line types.CsvLine) {
	cols := []core.Col{
		text.NewCol(3, "", cellText()),
		text.NewCol(1, line.Descricao, cellText()),
		text.NewCol(2, line.SaldoAnterior, cellText()),
		text.NewCol(1, line.ValDebito, cellText()),
		text.NewCol(1, line.ValCredito, cellText()),
		text.NewCol(2, line.SaldoPeriodo, cellText()),
		text.NewCol(2, line.SaldoAtual, cellText()),
	}

	var rowStyle *props.Cell
	if len(strings.TrimSpace(line.Conta)) > 4 {
		rowStyle = &props.Cell{BackgroundColor: Gray()}
	}

	m.AddRow(4, cols...).WithStyle(rowStyle)
}

func cellDescription() props.Text {
	return props.Text{
		Size:   6,
		Top:    1,
		Bottom: 1,
		Align:  align.Left,
		Style:  fontstyle.Bold,
	}
}

func cellText() props.Text {
	return props.Text{
		Size:  8,
		Align: align.Center,
		Style: fontstyle.Normal,
	}
}
