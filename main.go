package main

import (
	"fmt"
	"net/http"
	"rsc.io/quote"
)


const Pi float32 = 3.1416
const (
	a = 1
	b = 2 
)

const (
	lunes = a + 1
	martes = 2
	miercoales = 3
	jueves = 4
	viernes = 5
)
func main() {

		fmt.Println("Servidor corriendo en http://localhost:8080")
		fmt.Println("Hola mundo desde Go + Docker 🔥")
		fmt.Println(quote.Go)

		/* Declaracion de variables*/
/*		var (
         firstName, lastName, age  = "alex","romero",34
		)*/
	//	s := "100"
		
	/*	i,_ := strconv.Atoi(s)
		i,_ := strconv.Itoa(s)*/
	    var integer16 int16 = 50
	    var integer32 int32 = 100
	    fmt.Println(int32(integer16) + integer32)


	err := http.ListenAndServe(":8080", nil) 

	if err != nil {
		panic(err)
	}
}