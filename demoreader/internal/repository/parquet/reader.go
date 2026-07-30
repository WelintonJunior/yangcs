package repository

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"
)

const datasetsServerURL = "https://datasets-server.huggingface.co/parquet?dataset=blanchon/cs2_dataset_demo"
const cacheDir = "data/parquet_cache"

type DemoRow struct {
	MatchID          int    `gorm:"column:match_id"`
	HLTVDemoID       int    `gorm:"column:hltv_demo_id"`
	Event            string `gorm:"column:event"`
	Team1            string `gorm:"column:team1"`
	Team2            string `gorm:"column:team2"`
	MapName          string `gorm:"column:map_name"`
	FileName         string `gorm:"column:file_name"`
	AnalysisFileName string `gorm:"column:analysis_file_name"`
	MetaFileName     string `gorm:"column:meta_file_name"`
}

type Reader struct {
	Db *gorm.DB
}

func NewReader(db *gorm.DB) *Reader {
	return &Reader{Db: db}
}

func fetchParquetURLs() ([]string, error) {
	resp, err := http.Get(datasetsServerURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		ParquetFiles []struct {
			URL string `json:"url"`
		} `json:"parquet_files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	urls := make([]string, 0, len(result.ParquetFiles))
	for _, f := range result.ParquetFiles {
		urls = append(urls, f.URL)
	}
	return urls, nil
}

// downloadParquet baixa um parquet para cache local e retorna o caminho; usa cache se já existir.
func downloadParquet(url string) (string, error) {
	if err := os.MkdirAll(cacheDir, 0750); err != nil {
		return "", err
	}

	parts := strings.Split(url, "/")
	localPath := filepath.Join(cacheDir, parts[len(parts)-1])

	if _, err := os.Stat(localPath); err == nil {
		return localPath, nil
	}

	resp, err := http.Get(url) // net/http segue redirects automaticamente
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("erro ao baixar %s: %s", url, resp.Status)
	}

	f, err := os.Create(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", err
	}
	return localPath, nil
}

func (r *Reader) Find(filter string) ([]DemoRow, error) {
	r.Db.Exec("INSTALL parquet; LOAD parquet;")

	urls, err := fetchParquetURLs()
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar URLs dos parquets: %w", err)
	}

	localPaths := make([]string, 0, len(urls))
	for _, url := range urls {
		path, err := downloadParquet(url)
		if err != nil {
			return nil, fmt.Errorf("erro ao baixar parquet: %w", err)
		}
		localPaths = append(localPaths, "'"+path+"'")
	}

	query := fmt.Sprintf(`
		SELECT match_id, hltv_demo_id, event, team1, team2, map_name,
		       file_name, analysis_file_name, meta_file_name
		FROM read_parquet([%s])
		WHERE event LIKE ?
	`, strings.Join(localPaths, ","))

	var rows []DemoRow
	res := r.Db.Raw(query, filter).Scan(&rows)
	return rows, res.Error
}
