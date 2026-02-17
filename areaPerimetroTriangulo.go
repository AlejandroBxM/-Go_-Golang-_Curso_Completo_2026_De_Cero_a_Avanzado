package main

import (
	"fmt"
	"math"
)

func main() {
	// Constante para precisión decimal
	const precision = 2

	// Variables
	var lado1, lado2 float64
	var hipotenusa, area, perimetro float64

	// Entrada de datos
	fmt.Print("Ingrese lado 1: ")
	fmt.Scanln(&lado1)

	fmt.Print("Ingrese lado 2: ")
	fmt.Scanln(&lado2)

	// Cálculos
	hipotenusa = math.Sqrt(math.Pow(lado1, 2) + math.Pow(lado2, 2))
	area = (lado1 * lado2) / 2
	perimetro = lado1 + lado2 + hipotenusa
 
	// Salida con dos decimales
	fmt.Printf("Área: %.*f\n", precision, area)
	fmt.Printf("Perímetro: %.*f\n", precision, perimetro)
}
