package main

import ("fmt";"bufio";"os") 

type Persona struct {
	nombre string
	edad int
	correo string
}

type Tarea struct {
	nombre string
	desc string
	completado bool
}

type ListaTareas struct {
   tareas []Tarea
}

func (l *ListaTareas)agregarTarea(t Tarea) {
	l.tareas = append(l.tareas,t)
}

func (l *ListaTareas)marcarCompletado(index int) {
	l.tareas[index].completado =  true
}

func (l *ListaTareas)editarTarea(index int, t Tarea) {
	l.tareas[index] = t
}

func (l *ListaTareas)eliminarTareas(index int) {
	l.tareas = append(l.tareas[:index] , l.tareas[index+1:]...)
}



 func main() {

	var a  = [...]int{10,20,30,40,50} 
        a[0] = 100
		a[1] = 200

		for i :=0; i<len(a); i++{
			fmt.Println(a[2])
		}

         /*Si queremos solo el valor  reemplazo el index por _**/
		for index, value := range a {
            fmt.Printf("Indice: %d, Valor: %d\n",index, value)
		}

		var matriz = [3][3] int {{1,2,3},{4,5,6},{7,8,9}}
        fmt.Println(matriz)

		/* Maps */

		colors := map[string]string{
			"rojo":"#FF0000",
			"verde": "#00FF00",
			"azul": "#000FF",
		}

		fmt.Println(colors)
		colors["negro"] ="#00000"

		fmt.Println(colors)
		valor,ok := colors["rojo"]
		fmt.Println(valor,ok)

		delete(colors,"negro")

        fmt.Println(colors)

        var p Persona
		p.nombre = "alex"
		p.edad = 28
		p.correo = "alex@correo.com"

		//pe := Persona {"alexi",28, "correo"} 

       /*proyecto del capitulo   **/
	   lista := ListaTareas{}
       leer := bufio.NewReader(os.Stdin)

	   for {
			var opcion int
			fmt.Println("Seleccione una opcion: \n",
		                "1. Agregar tarea \n",
	                    "2. Agregar tarea como completada \n",
	                    "3. Editar tarea \n",
	                    "4. Eliminar tarea \n",
	                    "5. Salir \n",)

						fmt.Print("Ingrese la opcion:")
		                fmt.Scanln(&opcion)

						switch opcion {
						case 1:
                            var t Tarea
							fmt.Print("Ingrese el nombre de la Tarea:")
							t.nombre, _  = leer.ReadString('\n')
							                            
							fmt.Print("Ingrese la descripcion de la Tarea:")
							t.desc,_  = leer.ReadString('\n')
                          
							lista.agregarTarea(t)
							fmt.Println("Tarea agregada correctamente.")
						
						case 2:
							var index int
                            fmt.Print("Ingrese el indice de la tarea que desea marcar como completada:")
							fmt.Scanln(&index)
							lista.marcarCompletado(index)
							fmt.Println("Tarea marcada como completada correctamentes.")

						case 3:
							var index int
							var t Tarea
							fmt.Print("Ingrese el indice de la tarea que desea desea actualizar:")
							fmt.Scanln(&index)
							fmt.Print("Ingrese el nombre de la Tarea:")
							t.nombre, _  = leer.ReadString('\n')
							fmt.Print("Ingrese la descripcion de la Tarea:")
							t.desc,_  = leer.ReadString('\n')
                            lista.editarTarea(index,t)
                            fmt.Println("Tarea actualizada correctamente.")

						case 4:
							var index int 
							fmt.Print("Ingrese el indice de la tarea que desea eliminar:")
							fmt.Scanln(&index)
							lista.eliminarTareas(index)
							fmt.Println("Tarea eliminada correctamente.")

						case 5:	
						    fmt.Println("Saliendo del programa...........") 
                            return
						default:
							fmt.Println("opcion invalida") 
						}
								
						fmt.Println("Lista de tareas: ")
		                fmt.Println("=========================================================")
		                for i,t := range lista.tareas {
			                fmt.Printf("%d. %s - %s - Completado: %t\n"  , i, t.nombre, t.desc, t.completado)
		                }
                        fmt.Println("=========================================================")
		}
 }