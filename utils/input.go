package utils

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

// ReadString lee una cadena de texto desde la consola, mostrando un mensaje
func ReadString(prompt string) string {
	for {
		fmt.Print(prompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("❌ Error leyendo la entrada, intenta de nuevo.")
			continue
		}

		input = strings.TrimSpace(input)
		// Validación opcional: no permitir cadenas vacías si lo deseas, o simplemente retornar
		if input == "" {
			fmt.Println("❌ La entrada no puede estar vacía. Intenta de nuevo.")
			continue
		}
		return input
	}
}

// ReadInt lee un entero desde la consola, con una función de validación opcional
func ReadInt(prompt string, validator func(int) error) int {
	for {
		input := ReadString(prompt)

		val, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("❌ Debes ingresar un número entero válido (ej. 10). Intenta de nuevo.")
			continue
		}

		if validator != nil {
			if err := validator(val); err != nil {
				fmt.Printf("❌ %v\n", err)
				continue
			}
		}

		return val
	}
}

// ReadFloat lee un número decimal desde consola, con función de validación opcional
func ReadFloat(prompt string, validator func(float64) error) float64 {
	for {
		input := ReadString(prompt)

		val, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("❌ Debes ingresar un número decimal válido (ej. 10.5). Intenta de nuevo.")
			continue
		}

		if validator != nil {
			if err := validator(val); err != nil {
				fmt.Printf("❌ %v\n", err)
				continue
			}
		}

		return val
	}
}
