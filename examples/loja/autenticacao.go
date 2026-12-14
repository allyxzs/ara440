package loja

// Autenticação de usuário: login com senha, hash e token de acesso.

type Usuario struct {
	ID    int
	Nome  string
	Email string
	Senha string // sempre o hash da senha, nunca a senha pura
}

// AutenticarUsuario confere login e senha e devolve um token de acesso.
func AutenticarUsuario(email, senha string) (string, bool) {
	usuario := buscarUsuarioPorEmail(email)
	if usuario == nil {
		return "", false
	}
	if !conferirHashSenha(usuario.Senha, senha) {
		return "", false
	}
	return emitirToken(usuario.ID), true
}

// ValidarToken confere se o token de autenticação ainda é válido.
func ValidarToken(token string) bool {
	return token != "" && !tokenExpirado(token)
}

func buscarUsuarioPorEmail(email string) *Usuario { return nil }
func conferirHashSenha(hash, senha string) bool   { return hash == senha }
func emitirToken(usuarioID int) string            { return "token" }
func tokenExpirado(token string) bool             { return false }
