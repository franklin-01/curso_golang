// Package recentes tem um cache que esquece o que nao e usado.
package recentes

import "sync"

type no[K comparable, V any] struct {
	chave             K
	valor             V
	anterior, proximo *no[K, V]
}

// Cache com um maximo de itens. Crie com Novo.
type Cache[K comparable, V any] struct {
	maximo int

	mu   sync.Mutex
	nos  map[K]*no[K, V] // protegido por mu
	lado no[K, V]        // sentinela: proximo e o mais novo; anterior, o mais antigo
}

// Novo cria um cache vazio.
func Novo[K comparable, V any](maximo int) *Cache[K, V] {
	c := &Cache[K, V]{maximo: maximo, nos: make(map[K]*no[K, V])}
	c.lado.anterior, c.lado.proximo = &c.lado, &c.lado
	return c
}

func soltar[K comparable, V any](n *no[K, V]) {
	n.anterior.proximo = n.proximo
	n.proximo.anterior = n.anterior
}

func (c *Cache[K, V]) porNaFrente(n *no[K, V]) {
	n.anterior, n.proximo = &c.lado, c.lado.proximo
	n.anterior.proximo = n
	n.proximo.anterior = n
}

// Buscar devolve o valor, que passa a ser o mais novo.
func (c *Cache[K, V]) Buscar(chave K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, existe := c.nos[chave]
	if !existe {
		var zero V
		return zero, false
	}
	soltar(n)
	c.porNaFrente(n)
	return n.valor, true
}

// Por grava um valor, e esquece o mais antigo se nao couber.
func (c *Cache[K, V]) Por(chave K, valor V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, existe := c.nos[chave]
	if existe {
		soltar(n)
	} else {
		n = &no[K, V]{chave: chave}
		c.nos[chave] = n
	}
	n.valor = valor
	c.porNaFrente(n)
	if len(c.nos) > c.maximo {
		c.tirar(c.lado.anterior)
	}
}

func (c *Cache[K, V]) tirar(n *no[K, V]) {
	soltar(n)
	delete(c.nos, n.chave)
}

// Remover esquece uma chave, e diz se ela existia.
func (c *Cache[K, V]) Remover(chave K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, existe := c.nos[chave]
	if existe {
		c.tirar(n)
	}
	return existe
}

// Tamanho diz quantos itens ha.
func (c *Cache[K, V]) Tamanho() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.nos)
}

// Chaves lista as chaves, da mais nova para a mais antiga.
func (c *Cache[K, V]) Chaves() []K {
	c.mu.Lock()
	defer c.mu.Unlock()
	chaves := make([]K, 0, len(c.nos))
	for n := c.lado.proximo; n != &c.lado; n = n.proximo {
		chaves = append(chaves, n.chave)
	}
	return chaves
}
