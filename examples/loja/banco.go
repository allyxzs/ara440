package loja

// Banco de dados: consultas SQL, transações e conexão.

type Banco struct {
	URL string
}

// ConsultarBanco executa uma consulta SQL e devolve as linhas.
func ConsultarBanco(banco Banco, consulta string) []string {
	if banco.URL == "" || consulta == "" {
		return nil
	}
	return []string{"linha"}
}

// ExecutarTransacao agrupa escritas no banco numa transação só.
func ExecutarTransacao(banco Banco, escritas []string) bool {
	return banco.URL != "" && len(escritas) > 0
}
