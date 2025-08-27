package pdf

import "github.com/johnfercher/maroto/v2/pkg/props"

func DarkGray() *props.Color {
	return &props.Color{Red: 55, Green: 55, Blue: 55}
}

func Gray() *props.Color {
	return &props.Color{Red: 200, Green: 200, Blue: 200}
}

func Blue() *props.Color {
	return &props.Color{Red: 10, Green: 10, Blue: 150}
}

func Red() *props.Color {
	return &props.Color{Red: 150, Green: 10, Blue: 10}
}

func White() *props.Color {
	return &props.Color{Red: 255, Green: 255, Blue: 255}
}
