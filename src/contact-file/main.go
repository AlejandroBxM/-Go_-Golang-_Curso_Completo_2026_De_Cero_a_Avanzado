package main

import(
"fmt"
"os"
"log"
"encoding/json"
"bufio"
)

type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func saveContactsToFile(contacts []Contact) error {
	file, err := os.Create("contacts.json")
	if err != nil {
		return err
	}

	defer file.Close()
	encoder := json.NewEncoder(file)
	err = encoder.Encode(contacts)
	if err != nil {
		return err
	}
	 
    return nil
}
func loadContactsFromFile(contacts *[]Contact)error {
	file,err := os.Open("contacts.json")
	if err != nil {
		return err
	}

	defer file.Close()
	decoder := json.NewDecoder(file) 
	err = decoder.Decode(&contacts)
    if err != nil {
		return err
	}
     return nil
}


func divide(dividendo, divisor int)(int,error){
	
       defer func(){
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	validateZero(divisor)
	return dividendo / divisor,nil
}

func validateZero(divisor int) {
     
	if divisor == 0 {
		panic("No puedes dividir por cero")
	}
}

func main(){
	
	result, err := divide(10,0)
	file,err := os.OpenFile("info.log",os.O_CREATE| os.O_APPEND|os.O_WRONLY,0664)
	
	if err != nil{
       fmt.Println("Error: ",err)
	   log.Fatal(err)
	   return
	}

	fmt.Println("Resultado: ",result)
    
	
	/* DEFER */
	fileHola, errHola := os.Create("hola.txt") 
  	

	if errHola != nil {
		fmt.Println(err)
		log.Fatal(errHola)
	    return
	}

	defer file.Close()

   _, err = fileHola.Write([]byte("Hola, Alex Roel"))
   if err != nil {
	  fmt.Println(err)
	  log.Fatal(err)
     	return
   }

   log.SetOutput(file)
   log.Print("OYE, soy un log")
   /* Panic and Recover*/
 

   
   /* Contactow*/
   var contacts []Contact

   /* cargamois los ocntactos existentes desde el archivo*/
   erro := loadContactsFromFile(&contacts)
   if erro != nil {
	  fmt.Println("Error al cargar los contactos:", erro)
   }
    
   reader := bufio.NewReader(os.Stdin) 
   for{
	fmt.Print(" ==== GESTOR DE CONTACTOS ==== \n",
	"1. Agregar un contacto \n",
	"2. Mostrar todos los contactos\n",
	"3. Salir \n",
	"Elige una opcion\n",
	)
	var option int
	_,err = fmt.Scanln(&option)
	if err != nil {
	  fmt.Println("Error al leer la opcion:", err)
   }

     /* manejar la opcion del usiario */
	 switch option {
	 case 1:
		var c Contact
		fmt.Print("Nombre:")
		c.Name,_ = reader.ReadString('\n')

		fmt.Print("Email: ")
		c.Email,_ = reader.ReadString('\n')

		fmt.Print("Telefono: ")
		c.Phone,_ = reader.ReadString('\n')

		contacts = append(contacts,c)

		/* Guardar en un archivo json */
		if err := saveContactsToFile(contacts); err != nil {
			fmt.Println("Error al guardar el contacto:", err)
		}
	case 2:
			fmt.Println("=============================")
			for index, contact := range contacts{
				fmt.Printf("%d. Nombre: %s Email: %s Telefono: %s \n ",
			index+1, contact.Name, contact.Email, contact.Phone)
			}
            fmt.Println("===============================")
	case 3:
		return
		
	default:


	 }

   }


}