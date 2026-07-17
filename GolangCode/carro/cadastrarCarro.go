package carro

import "fmt"

func CadastrarCarro() Carro {

	var marcaOp string
	var modeloOp string
	var anoOp int
	var precoOp float64
	var potenciaOp float64
	var combustivelOp float64

	for {
		fmt.Println("Insira a Marca: ")
		fmt.Scan(&marcaOp)

		if !ValidarVazio(marcaOp) {
			fmt.Println("ERRO: A marca não pode ser vazia!")
			continue
		}

		fmt.Println("Insira o Modelo: ")
		fmt.Scan(&modeloOp)

		if !ValidarVazio(modeloOp) {
			fmt.Println("ERRO: O modelo não pode ser vazio!")
			continue
		}

		fmt.Println("Insira o Ano: ")
		fmt.Scan(&anoOp)

		if !ValidarAno(anoOp) {
			fmt.Println("ERRO: O ano não pode ser vazia!")
			continue
		}

		fmt.Println("Insira o Preço: ")
		fmt.Scan(&precoOp)

		if !ValidarPreco(precoOp) {
			fmt.Println("ERRO: O Preço não pode ser inferior a 0!")
			continue
		}

		fmt.Println("Insira a Potência (CV): ")
		fmt.Scan(&potenciaOp)

		if !ValidarPotencia(potenciaOp) {
			fmt.Println("ERRO: A potência não pode ser igual ou inferior a 0.")
			continue
		}

		fmt.Println("Insira o tamanho do tanque de Combustível (L): ")
		fmt.Scan(&combustivelOp)

		if !ValidarCombustivel(combustivelOp) {
			fmt.Println("ERRO: O combustível não pode ser igual ou inferior a 0.")
			continue
		}

		carro := Carro{
			Marca:  marcaOp,
			Modelo: modeloOp,
			Ano:    anoOp,
			Preco:  precoOp,
			Motor: Motor{
				Potencia:    potenciaOp,
				Combustivel: combustivelOp,
			},
		}
		return carro

	}
}
