package main

import "fmt"

type Duracao int

func (d Duracao) String() string {
	return fmt.Sprintf("%d:%02d", int(d)/60, int(d)%60)
}

type Musica struct {
	Titulo  string
	Artista string
	Duracao Duracao
}

type Playlist struct {
	Nome    string
	Musicas []Musica
}

func (p Playlist) Total() Duracao {
	var total Duracao
	for _, m := range p.Musicas {
		total += m.Duracao
	}
	return total
}

func (p Playlist) Filtrar(nome string, f func(Musica) bool) Playlist {
	nova := Playlist{Nome: nome}
	for _, m := range p.Musicas {
		if f(m) {
			nova.Musicas = append(nova.Musicas, m)
		}
	}
	return nova
}

func (p Playlist) PorArtista() map[string]int {
	contagem := make(map[string]int)
	for _, m := range p.Musicas {
		contagem[m.Artista]++
	}
	return contagem
}

func (p Playlist) Mostrar() {
	fmt.Printf("%s (%v)\n", p.Nome, p.Total())
	for _, m := range p.Musicas {
		fmt.Println("-", m.Titulo, m.Duracao)
	}
}

func main() {
	p := Playlist{Nome: "Estudo", Musicas: []Musica{
		{Titulo: "Chuva", Artista: "Bia", Duracao: 185},
		{Titulo: "Mar", Artista: "Leo", Duracao: 240},
		{Titulo: "Sol", Artista: "Bia", Duracao: 61},
	}}
	p.Mostrar()
	p.Filtrar("Longas", func(m Musica) bool { return m.Duracao > 180 }).Mostrar()
	fmt.Println("Musicas da Bia:", p.PorArtista()["Bia"])
}
