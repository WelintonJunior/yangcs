package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/WelintonJunior/darktube-lib/utils"
	"github.com/WelintonJunior/yangcs/infraestructure"
	"github.com/WelintonJunior/yangcs/internal/worker"
)

func main() {
	var err error
	if err = utils.LoadEnvMem(); err != nil {
		panic(err)
	}

	migrateCmd := flag.NewFlagSet("migrate", flag.ExitOnError)
	migrateOp := migrateCmd.String("o", "", "operação: up ou down")

	if len(os.Args) < 2 {
		fmt.Println("uso: main.go <comando> [opções]")
		os.Exit(1)
	}

	Db, err := infraestructure.ConnectDB()
	if err != nil {
		fmt.Println("Erro ao conectar ao banco de dados:", err)
		return
	}
	fmt.Println("Conexão com o banco de dados estabelecida com sucesso:", Db)

	switch os.Args[1] {
	case "migrate":
		migrateCmd.Parse(os.Args[2:])
		switch *migrateOp {
		case "up":
			fmt.Println("Executando migrate up...")
			infraestructure.MigrateUp(Db)
			fmt.Println("Migrate up concluído.")
		case "down":
			fmt.Println("Executando migrate down...")
			infraestructure.MigrateDown(Db)
			fmt.Println("Migrate down concluído.")
		default:
			fmt.Println("operação inválida: use -o up ou -o down")
			os.Exit(1)
		}
	case "worker_up":
		duckDb, err := infraestructure.ConnectDuckDB()
		if err != nil {
			fmt.Println("Erro ao conectar ao DuckDB:", err)
			os.Exit(1)
		}
		worker.New(duckDb, Db).Run()
	default:
		fmt.Printf("comando desconhecido: %s\n", os.Args[1])
		os.Exit(1)
	}
}
