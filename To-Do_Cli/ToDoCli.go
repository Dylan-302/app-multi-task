package ToDoCli

import (
	"fmt"
	"app/utils"
)

// Estructura de tareas
type Tarea struct {
	Nombre      string
	Estado      bool
	Descripcion string
}

// Tareas guardadas
var tareasGuardadas []Tarea

func ToDoCli() {
	for {
		fmt.Println("\n==================================")
		fmt.Println("           TO-DO CLI")
		fmt.Println("==================================")
		fmt.Println("1: Crear tarea")
		fmt.Println("2: Listar tareas")
		fmt.Println("3: Marcar tarea como completada")
		fmt.Println("4: Eliminar tarea")
		fmt.Println("5: Volver al menú principal")

		opcion := utils.ReadString("Selecciona una opcion: ")

		switch opcion {
		case "1":
			crearTarea()
		case "2":
			listarTareas()
		case "3":
			marcarTareaComoCompletada()
		case "4":
			eliminarTarea()
		case "5":
			return // Regresar a main.go
		default:
			fmt.Println("❌ Opocion no valida")
		}
	}
}

func crearTarea() {
	fmt.Println("\n-- Crear Tarea --")
	nombre := utils.ReadString("Ingresa el nombre de la tarea: ")
	descripcion := utils.ReadString("Ingresa la descripcion de la tarea: ")
	
	nuevaTarea := Tarea{
		Nombre:      nombre,
		Descripcion: descripcion,
		Estado:      false,
	}

	tareasGuardadas = append(tareasGuardadas, nuevaTarea)
	fmt.Println("✅ Tarea creada con exito")
}

func listarTareas() {
	if len(tareasGuardadas) == 0 {
		fmt.Println("⚠️ No hay tareas guardadas.")
		return
	}
	fmt.Println("\n-- Tareas Guardadas --")
	for i, tarea := range tareasGuardadas {
		estadoString := "Pendiente"
		if tarea.Estado {
			estadoString = "Completada ✅"
		}
		// Printf en lugar de Println para formatear con %d y %s
		fmt.Printf("%d. [%s] %s - %s\n", i, estadoString, tarea.Nombre, tarea.Descripcion)
	}
}

func marcarTareaComoCompletada() {
	if len(tareasGuardadas) == 0 {
		fmt.Println("⚠️ No hay tareas pendientes.")
		return
	}
	listarTareas()
	
	numero := utils.ReadInt("Ingresa el numero de la tarea que quieres marcar como completada: ", func(v int) error {
		if v < 0 || v >= len(tareasGuardadas) {
			return fmt.Errorf("numero de tarea no valido")
		}
		return nil
	})

	tareasGuardadas[numero].Estado = true
	fmt.Println("✅ Tarea marcada como completada")
}

func eliminarTarea() {
	if len(tareasGuardadas) == 0 {
		fmt.Println("⚠️ No hay tareas pendientes.")
		return
	}
	listarTareas()
	
	numero := utils.ReadInt("Ingresa el numero de la tarea que quieres eliminar: ", func(v int) error {
		if v < 0 || v >= len(tareasGuardadas) {
			return fmt.Errorf("numero de tarea no valido")
		}
		return nil
	})

	// Eliminar elemento del slice
	tareasGuardadas = append(tareasGuardadas[:numero], tareasGuardadas[numero+1:]...)
	fmt.Println("✅ Tarea eliminada con exito")
}
