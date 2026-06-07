package main

import (
	"fmt"
	"log"

	"fiscal-cidadao/internal/worker"
)

func main() {
	fmt.Println("Iniciando varredura e detalhamento na Câmara dos Deputados...")

	deputados, err := worker.BuscarDeputados()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("==================================================")

	for _, dep := range deputados {
		fmt.Printf("Deputado(a): %s (%s-%s)\n", dep.Nome, dep.SiglaPartido, dep.SiglaUf)

		despesas, err := worker.BuscarDespesas(dep.ID)
		if err != nil {
			fmt.Printf("  [!] Erro ao buscar despesas: %v\n", err)
			continue
		}

		gastosPorCategoria := make(map[string]float64)
		var totalGasto float64

		for _, d := range despesas {
			totalGasto += d.ValorDocumento
			gastosPorCategoria[d.TipoDespesa] += d.ValorDocumento
		}

		fmt.Printf("  -> Total gasto nas últimas %d notas: R$ %.2f\n", len(despesas), totalGasto)

		if len(gastosPorCategoria) > 0 {
			fmt.Println("  -> Detalhamento de gastos:")
			for categoria, valor := range gastosPorCategoria {
				fmt.Printf("       * %s: R$ %.2f\n", categoria, valor)
			}
		} else {
			fmt.Println("  -> Nenhum gasto encontrado nesta amostra.")
		}

		fmt.Println("==================================================")
	}
}
