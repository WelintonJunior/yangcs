package worker

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/WelintonJunior/yangcs/cmd/downloader"
	"github.com/WelintonJunior/yangcs/cmd/parser"
	"github.com/WelintonJunior/yangcs/domain"
	"github.com/WelintonJunior/yangcs/internal/repository"
	parquetRepository "github.com/WelintonJunior/yangcs/internal/repository/parquet"
	"gorm.io/gorm"
)

type Worker struct {
	duckDb     *gorm.DB
	pgDb       *gorm.DB
	downloader *downloader.Downloader
	parser     *parser.DemoParser
}

func New(duckDb *gorm.DB, pgDb *gorm.DB) *Worker {
	return &Worker{
		duckDb:     duckDb,
		pgDb:       pgDb,
		downloader: downloader.NewDownloader(),
		parser:     parser.New(pgDb),
	}
}

func (w *Worker) Run() {
	if os.Getenv("DOWNLOAD_DEMOS") == "true" {
		demos, err := parquetRepository.NewReader(w.duckDb).Find("%%")

		if err != nil {
			log.Println(err)
			return
		}

		for _, demo := range demos {
			err := w.SyncDuckDb(demo)

			if err != nil {
				log.Println(err)
			}

		}
	} else {
		log.Println("Skipping demo download.")
	}

	if err := w.ParseDemos(); err != nil {
		log.Println("erro ao analisar demo: %w", err)
	}

}

func (w *Worker) Process() error {
	if err := w.ParseDemos(); err != nil {
		return fmt.Errorf("erro ao analisar demo: %w", err)
	}

	return nil
}

func (w *Worker) SyncDuckDb(demoBase parquetRepository.DemoRow) error {
	if err := w.DownloadDemos(demoBase); err != nil {
		return fmt.Errorf("erro ao baixar demo: %w", err)
	}

	return nil
}

func (w *Worker) DownloadDemos(demoBase parquetRepository.DemoRow) error {
	var existing domain.Demo
	w.pgDb.Where("file_name = ? AND downloaded = true", demoBase.FileName).First(&existing)
	if existing.DemoID != 0 {
		return nil
	}

	// localFile: data/demos/{matchID}/{filename}.dem
	localFile := filepath.Join("data", "demos", fmt.Sprintf("%d", demoBase.MatchID), filepath.Base(demoBase.FileName))

	demoRecord := domain.Demo{
		DemoID:       demoBase.HLTVDemoID,
		MatchID:      uint(demoBase.MatchID),
		FileName:     demoBase.FileName,
		MetaFileName: demoBase.MetaFileName,
		HLTVDemoID:   demoBase.HLTVDemoID,
		Downloaded:   false,
		Parsed:       false,
		Deleted:      false,
	}
	w.pgDb.Where(domain.Demo{DemoID: demoBase.HLTVDemoID}).FirstOrCreate(&demoRecord)

	if err := w.downloader.Download(demoBase.FileName, localFile); err != nil {
		return err
	}

	w.pgDb.Model(&domain.Demo{}).Where("demo_id = ?", demoRecord.DemoID).Update("downloaded", true)

	return nil
}

func (w *Worker) ParseDemos() error {
	if os.Getenv("PARSE_DEMOS") != "true" {
		log.Println("Skipping demo parsing.")
		return nil
	}

	falseValue := false
	trueValue := true

	demoRepository := repository.NewDemoRepository(w.pgDb)

	demos, err := demoRepository.FindAll(repository.DemoFilter{
		Downloaded: &trueValue,
		Parsed:     &falseValue,
	})

	if err != nil {
		return fmt.Errorf("erro ao buscar demos pendentes: %w", err)
	}

	for _, demo := range demos {
		localFolder := filepath.Join(
			"data",
			"demos",
			fmt.Sprintf("%d", demo.MatchID),
		)

		files, err := os.ReadDir(localFolder)
		if err != nil {
			log.Printf("erro ao ler pasta %s: %v", localFolder, err)
			continue
		}

		for _, file := range files {
			if filepath.Ext(file.Name()) != ".dem" {
				continue
			}

			demoFilePath := filepath.Join(localFolder, file.Name())

			log.Printf("Parsing demo: %s\n", demoFilePath)

			if err := w.parser.Parse(demoFilePath, demo); err != nil {
				log.Printf("erro ao parsear %s: %v", demoFilePath, err)
				continue
			}
		}

		// if err := w.pgDb.Model(&domain.Demo{}).
		// 	Where("demo_id = ?", demo.DemoID).
		// 	Update("parsed", true).Error; err != nil {
		// 	log.Printf("erro ao atualizar demo %d: %v", demo.DemoID, err)
		// }
	}

	return nil
}
