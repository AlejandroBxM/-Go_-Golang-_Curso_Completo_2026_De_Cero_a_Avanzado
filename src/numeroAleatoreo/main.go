package main

import (
	"time";
	"fmt";
	"math/rand"
)
func main() {

		fmt.Println("Servidor corriendo en http://localhost:8080")

		var i int
		
        if t := time.Now() ; time.Hour() < 12 {
            fmt.Print("Tarde!!!!!!")
        } else if time.Hour() < 17 {
            fmt.Print("Dejameen paz que no voy a hacer negoios ocn uds")
        } else {
			fmt.Println("Alejandro romero ")
		}

		switch os := runtime.GOOS; os {
					case "windows":
				fmt.Println("Go run -> Windows")
		    case "linux":
			    fmt.Println("Go run -> linux")
			case "darwin":
			    fmt.Println("Go run -> linux")
			default:
				fmt.Println("Go run -> Otro os")
		}
		for i := 1; i <= 10; i++ {
			fmt.Println(i)
			if i == 5{
				continue
			}
		}

		nombre := hello("jorge hernan")
	    fmt.Println(nombre)

		sum,mul := calc(1,2)
	    fmt.Println("La suma es: ",sum, "y la multiplicacion es ", mul)
  
		
        fmt.Println(rand.Int(100))  



}
func jugar() {

	numAleatorio := rand.Intn(100)
	var numIngresado int
	var intentos int
    const maxIntentos = 10

    for intentos < maxIntentos{
		intentos++
		fmt.Print("ingresa un numero (intentos restantes %d)",maxIntentos - intentos+1)
		fmt.Println(&numIngresado)

		if numIngresado == numAleatorio{
			fmt.Println("Felicidades adivinaste el numero!")
			jugarNuevamente()
			return
		}else if numIngresado < numAleatorio{
            fmt.Println("el numero a adivinar es mayor")
			return
		}else if numIngresado > numAleatorio{
            fmt.Println("el numero a adivinar es menor")
			return
		}
	}	
            fmt.Println("Se acabaron los intentos. El numero era:", numAleatorio)
			jugarNuevamente()
}

func jugarNuevamente(){
	
	var eleccion string
	fmt.Print("Quieres jugar nuevamente? (s/n): ")
	fmt.Scanln(&eleccion)

	switch eleccion {
	case "s":
		jugar()
	case "n":
		fmt.Print("Gracias por jugar")
	default:
		fmt.Print("Eleccoin invalida. intente nuevamente")
		jugarNuevamente()
	}


}



func hello(name string) string{
	return "Hola, "+ name
}

func cal(a,b int )(sum,mul int){

	sum :=sum+mul
	mul := sum*mul
    return
}


