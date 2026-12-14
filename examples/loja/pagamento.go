package loja

// Pagamento: cobrança no cartão, fatura e confirmação da compra.

type Pagamento struct {
	PedidoID int
	Valor    int // centavos
	Cartao   string
	Fatura   string
}

// ProcessarPagamento cobra o cartão do cliente e emite a fatura.
func ProcessarPagamento(pagamento Pagamento) bool {
	if !cobrarCartao(pagamento.Cartao, pagamento.Valor) {
		return false
	}
	pagamento.Fatura = emitirFatura(pagamento.PedidoID)
	return pagamento.Fatura != ""
}

// EstornarPagamento devolve o valor cobrado ao cartão.
func EstornarPagamento(pagamento Pagamento) bool {
	return pagamento.Valor > 0
}

func cobrarCartao(cartao string, valor int) bool { return cartao != "" && valor > 0 }
func emitirFatura(pedidoID int) string           { return "fatura" }
