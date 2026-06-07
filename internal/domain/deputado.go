package domain

type RespostaDeputados struct {
	Dados []Deputado `json:"dados"`
}

type Deputado struct {
	ID           int    `json:"id"`
	Nome         string `json:"nome"`
	SiglaPartido string `json:"siglaPartido"`
	SiglaUf      string `json:"siglaUf"`
}