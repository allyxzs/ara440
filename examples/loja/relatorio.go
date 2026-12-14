package loja

// Relatório de vendas: totais por período para a gerência.

type Relatorio struct {
	Periodo string
	Vendas  int
	Receita int
}

// GerarRelatorio soma vendas e receita do período indicado.
func GerarRelatorio(periodo string, vendas []int) Relatorio {
	total := 0
	for _, venda := range vendas {
		total += venda
	}
	return Relatorio{Periodo: periodo, Vendas: len(vendas), Receita: total}
}
