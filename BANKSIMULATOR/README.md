# Bank Simulator

Un simulador bancario desarrollado en Go con una arquitectura limpia (Repositorio/Servicio/Controlador). Utiliza SQLite local como almacenamiento y `go-chi/chi` para el enrutamiento HTTP.

## Características

- Base de datos local automática con migraciones en SQLite (`modernc.org/sqlite` sin CGO).
- Cuentas corrientes y de ahorro.
- Depósitos y retiros garantizando que no se retire más fondos de los disponibles.
- Transferencias atómicas entre cuentas mediante la prevención técnica de condiciones de carrera con Mutex (`sync.Mutex`).
- APIs estructuradas devolviendo JSON coherente.

## Estructura del Código

```text
BANKSIMULATOR/
├── cmd/
│   └── server.go
├── internal/
│   ├── account/
│   │   ├── handler.go, model.go, repository.go, service.go
│   ├── transaction/
│   │   ├── handler.go, model.go, repository.go, service.go
│   └── transfer/
│       ├── handler.go, model.go, service.go
└── pkg/
    └── db/
        └── sqlite.go
```

## Instalación y Uso

1. Ejecuta la aplicación CLI principal (`go run main.go`).
2. Selecciona la opción `4: BANK SIMULATOR`. 
3. El puerto HTTP abrirá en `localhost:8080`.
4. El archivo SQLite local se generará en la raíz como `bank.db`.

### Endpoints
*Reemplaza `{id}` y `{from_account_id}`, `{to_account_id}` con los UUID generados.*

**Crear una Cuenta:**
```sh
curl -X POST http://localhost:8080/accounts \
     -H "Content-Type: application/json" \
     -d '{"owner": "Alice", "type": "savings"}'
```

**Listar todas las Cuentas:**
```sh
curl -X GET http://localhost:8080/accounts
```

**Obtener una Cuenta Específica:**
```sh
curl -X GET http://localhost:8080/accounts/{id}
```

**Depositar Dinero:**
```sh
curl -X POST http://localhost:8080/accounts/{id}/deposit \
     -H "Content-Type: application/json" \
     -d '{"amount": 500.50}'
```

**Retirar Dinero:**
```sh
curl -X POST http://localhost:8080/accounts/{id}/withdraw \
     -H "Content-Type: application/json" \
     -d '{"amount": 100.50}'
```

**Obtener el Historial de Transacciones de una Cuenta:**
```sh
curl -X GET http://localhost:8080/accounts/{id}/transactions
```

**Realizar una Transferencia:**
```sh
curl -X POST http://localhost:8080/transfers \
     -H "Content-Type: application/json" \
     -d '{
       "from_account_id": "ACC-ID-1",
       "to_account_id": "ACC-ID-2",
       "amount": 50.0
     }'
```
