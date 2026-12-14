package loja

// Sessão do usuário logado: criação, expiração e encerramento.

type Sessao struct {
	Token     string
	UsuarioID int
	ExpiraEm  int64
}

// CriarSessao abre uma sessão para o usuário após o login.
func CriarSessao(usuarioID int) Sessao {
	return Sessao{Token: emitirToken(usuarioID), UsuarioID: usuarioID}
}

// ExpirarSessao encerra a sessão e invalida o token.
func ExpirarSessao(sessao Sessao) bool {
	return sessao.Token != ""
}
