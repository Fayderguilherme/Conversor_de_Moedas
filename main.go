package main

import (
	"fmt"
)

func main() {

	for {

		var brl float64
		var opcao int
		var conversao float64

		fmt.Println("Escolha a moeda que vc quer converte")
		fmt.Println("1 - Dólar (USD) 2 - Euro (EUR) 3 - Libra Esterlina (GBP) 4 - Bitcoin (BTC) 0 - Sair do programa")

		fmt.Scan(&opcao)

		switch opcao {
		case 1:
			fmt.Println("Digite um valor em reais")
			fmt.Scan(&brl)
			conversao = converterParaDolar(brl)
			fmt.Printf("A conversão em Dólar é: $ %.2f\n", conversao)

		case 2:
			fmt.Println("Digite um valor em reais")
			fmt.Scan(&brl)
			conversao = coverterParaEuro(brl)
			fmt.Printf("A conversão em Euro é: $ %.2f\n", conversao)

		case 3:
			fmt.Println("Digite um valor em reais")
			fmt.Scan(&brl)
			conversao = coverterParaLibra(brl)
			fmt.Printf("A conversão em Libra é: $ %.2f\n", conversao)

		case 4:
			fmt.Println("Digite um valor em reais")
			fmt.Scan(&brl)
			conversao = coverterParaBtc(brl)
			fmt.Printf("A conversão em Bitcoin é: $ %.8f\n", conversao)

		case 0:
			fmt.Println("Vc saiu")
			return

		default:
			fmt.Println("Opcao inválida")
		}

	}
}

func converterParaDolar(brl float64) float64 {
	return brl / 5.0
}

func coverterParaEuro(brl float64) float64 {
	return brl / 5.50
}

func coverterParaLibra(brl float64) float64 {
	return brl / 6.40
}

func coverterParaBtc(brl float64) float64 {
	return brl / 342.557
}
