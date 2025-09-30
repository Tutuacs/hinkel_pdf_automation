package types

type CsvLine struct {
	Conta         string
	Descricao     string
	SaldoAnterior string
	ValDebito     string
	ValCredito    string
	SaldoPeriodo  string
	SaldoAtual    string
}

type CsvHeader struct {
	Empresa          string
	Revenda          string
	Relatorio        string
	De_Ate           string
	NivelSelecionado string
	DataGeracao      string
}
