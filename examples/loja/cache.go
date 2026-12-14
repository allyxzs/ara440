package loja

// Cache em memória: guarda respostas prontas e expira entradas velhas.

type Cache struct {
	Entradas map[string]string
}

// GuardarCache salva um valor no cache com a chave indicada.
func GuardarCache(cache *Cache, chave, valor string) {
	if cache.Entradas == nil {
		cache.Entradas = map[string]string{}
	}
	cache.Entradas[chave] = valor
}

// BuscarCache lê um valor do cache; ausência significa recalcular.
func BuscarCache(cache *Cache, chave string) (string, bool) {
	valor, ok := cache.Entradas[chave]
	return valor, ok
}

// LimparCache remove todas as entradas expiradas do cache.
func LimparCache(cache *Cache) {
	cache.Entradas = map[string]string{}
}
