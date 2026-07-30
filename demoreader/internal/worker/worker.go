package worker

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/WelintonJunior/yangcs/cmd/downloader"
	"github.com/WelintonJunior/yangcs/domain"
	repository "github.com/WelintonJunior/yangcs/internal/repository/parquet"
	"gorm.io/gorm"
)

type Worker struct {
	duckDb     *gorm.DB
	pgDb       *gorm.DB
	downloader *downloader.Downloader
	// parser     *parser.Parser
}

func New(duckDb *gorm.DB, pgDb *gorm.DB) *Worker {
	return &Worker{
		duckDb:     duckDb,
		pgDb:       pgDb,
		downloader: downloader.NewDownloader(),
		// parser:     parser.New(),
	}
}

func (w *Worker) Run() {
	demos, err := repository.NewReader(w.duckDb).Find("%%")

	if err != nil {
		log.Println(err)
		return
	}

	for _, demo := range demos {

		err := w.Process(demo)

		if err != nil {
			log.Println(err)
		}

	}

}

func (w *Worker) Process(demoBase repository.DemoRow) error {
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
