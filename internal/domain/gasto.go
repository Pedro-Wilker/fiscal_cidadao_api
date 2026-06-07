package domain

type RespostaDespesas struct {
	Dados []Despesa `json:"dados"`
}

type Despesa struct {
	Ano            int     `json:"ano"`
	Mes            int     `json:"mes"`
	TipoDespesa    string  `json:"tipoDespesa"`
	NomeFornecedor string  `json:"nomeFornecedor"`
	ValorDocumento float64 `json:"valorDocumento"`
}
