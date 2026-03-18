package BANKSIMULATOR

import (
	"fmt"
	"log"

	"app/BANKSIMULATOR/internal/account"
	"app/BANKSIMULATOR/internal/transaction"
	"app/BANKSIMULATOR/internal/transfer"
	"app/BANKSIMULATOR/pkg/db"
	"app/utils"
)

func BANKSIMULATOR() {
	fmt.Println("\n--- Inicializando Base de Datos del Banco ---")
	database, err := db.InitDB("bank.db")
	if err != nil {
		log.Fatalf("❌ Error al inicializar DB: %v", err)
	}

	accRepo := account.NewRepository(database)
	txRepo := transaction.NewRepository(database)

	accSvc := account.NewService(accRepo)
	txSvc := transaction.NewService(txRepo, accRepo)
	transferSvc := transfer.NewService(txSvc)

	for {
		fmt.Println("\n==================================")
		fmt.Println("  🏦 BIENVENIDO AL BANCO SIMULADOR ")
		fmt.Println("==================================")
		fmt.Println("1: Crear cuenta")
		fmt.Println("2: Listar cuentas (y ver ID/saldo)")
		fmt.Println("3: Depositar")
		fmt.Println("4: Retirar")
		fmt.Println("5: Transferir (entre dos cuentas)")
		fmt.Println("6: Volver al menú principal")

		opcion := utils.ReadString("Selecciona una opción: ")

		switch opcion {
		case "1":
			nombre := utils.ReadString("Nombre del titular: ")
			tipo := utils.ReadString("Tipo de cuenta (savings / checking): ")
			
			if tipo != "savings" && tipo != "checking" {
				fmt.Println("❌ El tipo debe ser 'savings' o 'checking'.")
				continue
			}

			acc, err := accSvc.CreateAccount(nombre, tipo)
			if err != nil {
				fmt.Printf("❌ Error creando cuenta: %v\n", err)
			} else {
				fmt.Printf("✅ Cuenta creada exitosamente. ID: %s | Titular: %s\n", acc.ID, acc.Owner)
			}

		case "2":
			cuentas, err := accSvc.GetAccounts()
			if err != nil {
				fmt.Printf("❌ Error obteniendo cuentas: %v\n", err)
				continue
			}
			if len(cuentas) == 0 {
				fmt.Println("⚠️ No hay cuentas registradas.")
				continue
			}
			fmt.Println("\n--- Lista de Cuentas ---")
			for _, c := range cuentas {
				fmt.Printf("ID: %s | Titular: %20s | Tipo: %10s | Saldo: $%.2f\n", c.ID, c.Owner, c.Type, c.Balance)
			}

		case "3":
			id := utils.ReadString("Ingresa el ID de la cuenta para depositar: ")
			amount := utils.ReadFloat("Monto a depositar: ", func(v float64) error {
				if v <= 0 {
					return fmt.Errorf("El monto debe ser mayor a 0")
				}
				return nil
			})
			
			tx, err := txSvc.Deposit(id, amount)
			if err != nil {
				fmt.Printf("❌ Error al depositar: %v\n", err)
			} else {
				fmt.Printf("✅ Depósito exitoso. ID Transacción: %s\n", tx.ID)
			}

		case "4":
			id := utils.ReadString("Ingresa el ID de la cuenta para retirar: ")
			amount := utils.ReadFloat("Monto a retirar: ", func(v float64) error {
				if v <= 0 {
					return fmt.Errorf("El monto debe ser mayor a 0")
				}
				return nil
			})
			
			tx, err := txSvc.Withdraw(id, amount)
			if err != nil {
				fmt.Printf("❌ Error al retirar (fondo insuficiente?): %v\n", err)
			} else {
				fmt.Printf("✅ Retiro exitoso. ID Transacción: %s\n", tx.ID)
			}

		case "5":
			fmt.Println("\n-- Transferencia --")
			fromID := utils.ReadString("ID de cuenta ORIGEN: ")
			toID := utils.ReadString("ID de cuenta DESTINO: ")
			amount := utils.ReadFloat("Monto a transferir: ", func(v float64) error {
				if v <= 0 {
					return fmt.Errorf("El monto debe ser mayor a 0")
				}
				return nil
			})

			req := transfer.TransferRequest{
				FromAccountID: fromID,
				ToAccountID:   toID,
				Amount:        amount,
			}
			receipt, err := transferSvc.Transfer(req)
			if err != nil {
				fmt.Printf("❌ Error en transferencia: %v\n", err)
			} else {
				fmt.Printf("✅ Transferencia exitosa. ID Recibo: %s\n", receipt.ID)
			}

		case "6":
			return // Regresamos a main.go

		default:
			fmt.Println("❌ Opción no válida")
		}
	}
}
