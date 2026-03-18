package inventorimanager

import (
	"app/utils"
	"fmt"
	"os"
)

// Estructura para definir producto
type Producto struct {
	nombre   string
	precio   float64
	cantidad int
}

// Slice global donde guardaremos la lista de producto
var Productos []Producto

func Inventorimanager() {
	var opcion3 string

	for {

		fmt.Println("\n--- Bienvenido a Inventory Manager ---")
		fmt.Println("1: Agregar producto")
		fmt.Println("2: Listar inventario")
		fmt.Println("3: Eliminar producto")
		fmt.Println("4: Volver al menú principal")
		fmt.Println("5: Salir de la app")

		opcion3 = utils.ReadString("opcion: ")

		switch opcion3 {
		case "1":
			agregarproducto()
		case "2":
			Listarproducto()
		case "3":
			Eliminarproducto()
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

func agregarproducto() {
	var a Producto
	a.nombre = utils.ReadString("Nombre del producto: ")
	
	a.precio = utils.ReadFloat("Precio del producto: ", func(val float64) error {
		if val <= 0 {
			return fmt.Errorf("El precio debe ser mayor que 0.")
		}
		return nil
	})
	
	a.cantidad = utils.ReadInt("Cantidad del producto: ", func(val int) error {
		if val < 0 {
			return fmt.Errorf("La cantidad no puede ser negativa.")
		}
		return nil
	})

	Productos = append(Productos, a)
	fmt.Println("-> Producto agregado exitosamente.")

}

func Listarproducto() {
	if len(Productos) == 0 {
		fmt.Println("no hay productos registrados")
	}
	for i := 0; i < len(Productos); i++ {
		fmt.Printf("%d %s | precio: %.2f | cantidad: %d\n", i+1, Productos[i].nombre, Productos[i].precio, Productos[i].cantidad)
	}
}

func Eliminarproducto() {

	var opcion int

	// Mostrar lista
	fmt.Println("Lista de productos:")
	for i, e := range Productos {
		fmt.Printf("%d. %v\n", i, e)
	}

	// Pedir índice
	opcion = utils.ReadInt("Ingrese el número del producto a eliminar: ", func(val int) error {
		if val < 0 || val >= len(Productos) {
			return fmt.Errorf("Índice inválido")
		}
		return nil
	})

	// Eliminar
	Productos = append(Productos[:opcion], Productos[opcion+1:]...)

	// Mostrar resultado
	fmt.Println("✅ Producto eliminado")
	fmt.Println("Nueva lista:")

	for i, e := range Productos {
		fmt.Printf("%d. %v\n", i, e)
	}
}
