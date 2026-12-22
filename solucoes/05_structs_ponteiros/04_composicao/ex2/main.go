package main

import "fmt"

type Veiculo struct {
	Marca      string
	Velocidade int
}

func (v *Veiculo) Acelerar(n int) {
	v.Velocidade += n
}

func (v Veiculo) Descrever() string {
	return fmt.Sprintf("%s a %d km/h", v.Marca, v.Velocidade)
}

type Caminhao struct {
	Veiculo
	Carga int
}

func (c Caminhao) Descrever() string {
	return fmt.Sprintf("%s com %d toneladas", c.Veiculo.Descrever(), c.Carga)
}

func main() {
	carro := Veiculo{Marca: "Fusca"}
	caminhao := Caminhao{Veiculo: Veiculo{Marca: "Volvo"}, Carga: 20}
	carro.Acelerar(40)
	caminhao.Acelerar(40)
	fmt.Println(carro.Descrever())
	fmt.Println(caminhao.Descrever())
}
