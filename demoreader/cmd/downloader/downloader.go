package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const baseURL = "https://huggingface.co/datasets/blanchon/cs2_dataset_demo/resolve/main/"

type Downloader struct {
	client *http.Client
}

func NewDownloader() *Downloader {
	return &Downloader{
		client: &http.Client{
			Timeout: 2 * time.Minute,
		},
	}
}

// Download baixa um arquivo do HuggingFace.
//
// remoteFile:
//
//	demos/shard-europe-020c2c03/2393397/xi-vs-rebels-de_dust2.dem
//
// localFile:
//
//	data/demos/2393397/xi-vs-rebels-de_dust2.dem
func (d *Downloader) Download(remoteFile, localFile string) error {
	// Não baixa novamente se já existir
	if _, err := os.Stat(localFile); err == nil {
		fmt.Printf("Arquivo já existe: %s\n", localFile)
		return nil
	}

	// Cria a estrutura de diretórios
	if err := os.MkdirAll(filepath.Dir(localFile), 0755); err != nil {
		return fmt.Errorf("erro ao criar diretório: %w", err)
	}

	url := baseURL + remoteFile

	resp, err := d.client.Get(url)
	if err != nil {
		return fmt.Errorf("erro ao baixar arquivo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("erro HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(localFile)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("erro ao salvar arquivo: %w", err)
	}

	fmt.Printf("Download concluído: %s\n", localFile)

	return nil
}
