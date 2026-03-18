package STUDENMANAGER2

import (
	"app/utils"
	"fmt"
	"os"
)

// Estructura para definir un estudiante
type Estudiante struct {
	nombre string
	edad   int
	nota   float64
}

// Slice global donde guardaremos la lista de estudiantes
var estudiantes []Estudiante

func STUDENMANAGER2() {
	var opcion2 string

	for {
		fmt.Println("\n--- STUDENT MANAGER ---")
		fmt.Println("1: Agregar estudiante")
		fmt.Println("2: Lista de estudiantes")
		fmt.Println("3: Mejor estudiante")
		fmt.Println("4: Volver al menu principal")
		fmt.Println("5: Salir del programa")

		opcion2 = utils.ReadString("Opcion: ")

		switch opcion2 {
		case "1":
			agregarEstudiante()
		case "2":
			listarEstudiantes()
		case "3":
			mejorEstudiante()
		case "4":
			return // Regresa al menú principal
		case "5":
			fmt.Println("Saliendo del programa...")
			os.Exit(0)
		default:
			fmt.Println("Opcion no valida. Intente de nuevo.")
		}
	}
}

func agregarEstudiante() {
	var e Estudiante
	fmt.Print("Nombre del estudiante: ")
	fmt.Scanln(&e.nombre)
	fmt.Print("Edad: ")
	fmt.Scanln(&e.edad)
	fmt.Print("Nota: ")
	fmt.Scanln(&e.nota)

	estudiantes = append(estudiantes, e)
	fmt.Println("-> Estudiante agregado exitosamente.")
}

func listarEstudiantes() {
	if len(estudiantes) == 0 {
		fmt.Println("No hay estudiantes registrados aún.")
		return
	}
	fmt.Println("\n--- Lista de Estudiantes ---")
	for i, e := range estudiantes {
		fmt.Printf("%d. %s | Edad: %d | Nota: %.2f\n", i+1, e.nombre, e.edad, e.nota)
	}
}

func mejorEstudiante() {
	if len(estudiantes) == 0 {
		fmt.Println("No hay estudiantes registrados aún.")
		return
	}

	mejor := estudiantes[0]
	for _, e := range estudiantes {
		if e.nota > mejor.nota {
			mejor = e
		}
	}
	fmt.Printf("\n-> El mejor estudiante es %s con una nota de %.2f\n", mejor.nombre, mejor.nota)
}
