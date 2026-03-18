package main

import (
	"app/BANKSIMULATOR"
	STUDENMANAGER2 "app/STUDENTMANAGE2"
	"app/calculadora1"
	"app/inventorimanager"
	ToDoCli "app/To-Do_Cli"
	"fmt"
	"os"
)

func main() {

	for {
		fmt.Println("\n==================================")
		fmt.Println(" BIENVENIDO AL PROGRAMA PRINCIPAL ")
		fmt.Println("==================================")
		fmt.Println("1: CALCULATOR")
		fmt.Println("2: STUDENT MANAGER")
		fmt.Println("3: INVENTORY MANAGER")
		fmt.Println("4: BANK SIMULATOR")
		fmt.Println("5: TO-DO CLI")
		fmt.Println("6: EXIT")

		var opcion int
		fmt.Print("Opcion: ")
		fmt.Scanln(&opcion)

		switch opcion {

		case 1:
			calculadora1.Calculadora1()

		case 2:
			STUDENMANAGER2.STUDENMANAGER2()

		case 3:
			inventorimanager.Inventorimanager()

		case 4:
			BANKSIMULATOR.BANKSIMULATOR()

		case 5:
			ToDoCli.ToDoCli()

		case 6:
			fmt.Println("Saliendo del programa...")
			os.Exit(0)

		default:
			fmt.Println("Opcion no valida")
		}
	}

}
