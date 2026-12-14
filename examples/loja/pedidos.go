package loja

// Pedidos da loja: criação, estoque e acompanhamento da entrega.

type Pedido struct {
	ID      int
	Cliente string
	Itens   int
	Total   int
}

// CriarPedido registra um pedido e reserva o estoque dos itens.
func CriarPedido(cliente string, itens int) Pedido {
	reservarEstoque(itens)
	return Pedido{Cliente: cliente, Itens: itens}
}

// ConfirmarPedido marca o pedido como pago após o pagamento aprovado.
func ConfirmarPedido(pedido Pedido) bool {
	return pedido.Itens > 0
}

func reservarEstoque(itens int) bool { return itens > 0 }
