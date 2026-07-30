package cmd

import (
	"log"

	"github.com/WelintonJunior/darktube-lib/utils"
	"github.com/WelintonJunior/yangcs/infraestructure"
	"github.com/spf13/cobra"
)

var option string

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Comando para aplicar/remover atualizações no banco",
	Long: `Utilize esse comando para executar os scripts de aplicação das estruturas de tabelas, campos, indices
	no banco de dados, ou para remove-los, de acordo com a opção enviada por parâmetro.`,
	Run: func(cmd *cobra.Command, args []string) {
		var err error

		if err = utils.LoadEnvMem(); err != nil {
			panic(err)
		}

		switch option {
		case "up":
			infraestructure.MigrateUp(infraestructure.GetDB())
		case "down":
			infraestructure.MigrateDown(infraestructure.GetDB())
		default:
			log.Println("comando não reconhecido")
			return
		}

		if err != nil {
			panic(err)
		}

		log.Println("Migrations executadas com sucesso!")
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.Flags().StringVarP(&option, "option", "o", "up", "indica se deve ser executado comando para aplicar (up) ou remover (down) alterações no banco")
}
