package pdf

import (
	"github.com/Tutuacs/hinkel_line_automation/types"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/image"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"
)

// PageHeader retorna um slice de rows, que inclui o cabeçalho principal
// e o cabeçalho da tabela, permitindo um registro único como header do PDF.
func PageHeader(header types.CsvHeader, file_name string) []core.Row {
	return []core.Row{
		row.New(20).Add(
			image.NewFromFileCol(3, "./hinkel_logo.jpg", props.Rect{
				// Center:  true,
				Percent: 100,
			}),
			// Coluna da esquerda: Empresa, Revenda, Relatório
			col.New(8).Add(
				text.New(header.Empresa, props.Text{
					Size:  8,
					Style: fontstyle.Bold,
					Align: align.Left,
					Color: DarkGray(),
				}),
				text.New(header.Revenda, props.Text{
					Top:   4,
					Size:  8,
					Align: align.Left,
					Color: DarkGray(),
				}),
				text.New(header.Relatorio, props.Text{
					Top:   8,
					Size:  8,
					Align: align.Left,
					Color: DarkGray(),
				}),
				text.New(header.De_Ate, props.Text{
					Top:   8,
					Size:  12,
					Style: fontstyle.Bold,
					Align: align.Right,
					Color: DarkGray(),
				}),
				text.New(header.NivelSelecionado, props.Text{
					Top:   12,
					Size:  8,
					Style: fontstyle.Normal,
					Align: align.Left,
					Color: DarkGray(),
				}),
				text.New(header.DataGeracao, props.Text{
					Style: fontstyle.Italic,
					Top:   16,
					Size:  8,
					Align: align.Left,
					Color: DarkGray(),
				}),
			),
		),
		row.New(1).Add(),
		row.New(7).Add(
			text.NewCol(3, "Descrição da conta", props.Text{
				Top:   1.5,
				Size:  8,
				Align: align.Center,
				Style: fontstyle.Bold,
				Color: White(),
			}),
			text.NewCol(1, "Saldo Ant.", props.Text{
				Top:   1.5,
				Size:  8,
				Align: align.Center,
				Style: fontstyle.Bold,
				Color: White(),
			}),
			text.NewCol(2, "Débito", props.Text{
				Top:   1.5,
				Size:  8,
				Align: align.Center,
				Style: fontstyle.Bold,
				Color: White(),
			}),
			text.NewCol(2, "Crédito", props.Text{
				Top:   1.5,
				Size:  8,
				Align: align.Center,
				Style: fontstyle.Bold,
				Color: White(),
			}),
			text.NewCol(2, "Saldo Período", props.Text{
				Top:   1.5,
				Size:  8,
				Align: align.Center,
				Style: fontstyle.Bold,
				Color: White(),
			}),
			text.NewCol(2, "Saldo Atual", props.Text{
				Top:   1.5,
				Size:  8,
				Align: align.Center,
				Style: fontstyle.Bold,
				Color: White(),
			}),
		).WithStyle(&props.Cell{BackgroundColor: DarkGray()}),
		row.New(2),
	}
}
