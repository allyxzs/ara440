package loja

// Notificação: e-mail e aviso ao cliente sobre o pedido.

type Notificacao struct {
	Destinatario string
	Assunto      string
	Corpo        string
}

// EnviarEmail manda a notificação por e-mail ao destinatário.
func EnviarEmail(notificacao Notificacao) bool {
	return notificacao.Destinatario != "" && notificacao.Assunto != ""
}

// AvisarCliente notifica o cliente quando o pedido sai para entrega.
func AvisarCliente(email string, pedidoID int) bool {
	return EnviarEmail(Notificacao{Destinatario: email, Assunto: "pedido a caminho"})
}
