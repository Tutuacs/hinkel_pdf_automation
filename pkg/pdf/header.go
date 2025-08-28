package pdf

import (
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
func PageHeader(file_name string) []core.Row {
	return []core.Row{
		row.New(20).Add(
			image.NewFromFileCol(3, "./hinkel_logo.jpg", props.Rect{
				// Center:  true,
				Percent: 100,
			}),
			col.New(3),
			col.New(3).Add(
				text.New("Teste", props.Text{
					Size:  8,
					Align: align.Right,
					Color: White(),
				}),
				text.New("Tel: Teste", props.Text{
					Top:   12,
					Style: fontstyle.BoldItalic,
					Size:  8,
					Align: align.Right,
					Color: White(),
				}),
				text.New("www.Teste.com", props.Text{
					Top:   15,
					Style: fontstyle.BoldItalic,
					Size:  8,
					Align: align.Right,
					Color: White(),
				}),
			),
		),
		row.New(10).Add(
			text.NewCol(12, "Balancete por Divisão  -  "+file_name, props.Text{
				Top:   3,
				Style: fontstyle.Bold,
				Align: align.Left,
			}),
		),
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
		row.New(5),
	}
}
