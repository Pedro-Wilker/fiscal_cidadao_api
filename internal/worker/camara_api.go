package worker

import (
	"encoding/json"
	"fmt"
	"net/http"

	"fiscal-cidadao/internal/domain"
)

func BuscarDeputados() ([]domain.Deputado, error) {
	url := "https://dadosabertos.camara.leg.br/api/v2/deputados?idLegislatura=57&itens=10"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar na API da Câmara: %v", err)
	}
	defer resp.Body.Close()

	var resposta domain.RespostaDeputados
	if err := json.NewDecoder(resp.Body).Decode(&resposta); err != nil {
		return nil, fmt.Errorf("erro ao decodificar JSON: %v", err)
	}

	return resposta.Dados, nil
}

func BuscarDespesas(idDeputado int) ([]domain.Despesa, error) {

	url := fmt.Sprintf("https://dadosabertos.camara.leg.br/api/v2/deputados/%d/despesas?ano=2023&itens=15", idDeputado)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar despesas do deputado %d: %v", idDeputado, err)
	}
	defer resp.Body.Close()

	var resposta domain.RespostaDespesas
	if err := json.NewDecoder(resp.Body).Decode(&resposta); err != nil {
		return nil, fmt.Errorf("erro ao decodificar JSON de despesas: %v", err)
	}

	return resposta.Dados, nil
}
