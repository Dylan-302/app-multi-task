package calculadora1

import "fmt"

func Calculadora1() {

	fmt.Println("Ingrese el primer numero")
	var a int
	fmt.Scanln(&a)

	fmt.Println("Ingrese el segundo numero")
	var b int
	fmt.Scanln(&b)

	fmt.Println("Ingrese el tipo de operacion deseada")
	fmt.Println("suma")
	fmt.Println("resta")
	fmt.Println("multiplicacion")
	fmt.Println("division")

	var operacion string
	fmt.Scanln(&operacion)

	resultado, err := calculadora(a, b, operacion)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("El resultado es", resultado)
	}
}

func calculadora(a, b int, operacion string) (int, error) {

	switch operacion {

	case "suma":
		return a + b, nil

	case "resta":
		return a - b, nil

	case "division":
		if b == 0 {
			return 0, fmt.Errorf("no se puede dividir por cero")
		}
		return a / b, nil

	case "multiplicacion":
		return a * b, nil

	default:
		return 0, fmt.Errorf("entrada no valida")
	}
}
