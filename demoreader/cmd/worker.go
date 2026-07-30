package cmd

import (
	"fmt"
	"os"

	"github.com/WelintonJunior/darktube-lib/utils"
	"github.com/WelintonJunior/yangcs/infraestructure"
	"github.com/WelintonJunior/yangcs/internal/worker"
	"github.com/spf13/cobra"
)

var workerCmd = &cobra.Command{
	Use:   "worker_up",
	Short: "Comando para subir o worker",
	Long:  `Utilize esse comando para subir o worker.`,
	Run: func(cmd *cobra.Command, args []string) {

		var err error

		if err = utils.LoadEnvMem(); err != nil {
			panic(err)
		}

		duckDb, err := infraestructure.ConnectDuckDB()
		if err != nil {
			fmt.Println("Erro ao conectar ao DuckDB:", err)
			os.Exit(1)
		}

		pgDb, err := infraestructure.ConnectDB()
		if err != nil {
			fmt.Println("Erro ao conectar ao PostgreSQL:", err)
			os.Exit(1)
		}

		w := worker.New(duckDb, pgDb)
		w.Run()
	},
}

func init() {
	rootCmd.AddCommand(workerCmd)
}
