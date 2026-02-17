package main

import (
	"fmt"
	"log"
	"github.com/AlejandroBxM/goGrettings"
)

func main() {
	log.SetPrefix("Greetings")
	log.SetFlags(0)

	names := []string{"Alex","Roel","Juan "}
    messages, err := greetings.Hellos(names)

	message,err := greetings.Hello("Romero")
	if err != nil{
		log.Fatal(err)
	}
	
	fmt.Println(message)
	fmt.Println(messages)
}