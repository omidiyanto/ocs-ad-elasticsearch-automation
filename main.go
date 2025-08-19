// main.go
package main

import (
	"log"
	"ocs-ad-elasticsearch-automation/automation"
	"ocs-ad-elasticsearch-automation/client"

	"github.com/joho/godotenv"
)

func main() {
	// Memuat variabel dari file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: Tidak dapat memuat file .env. Menggunakan environment variables yang ada.")
	}

	// Memuat konfigurasi
	esCfg := client.LoadElasticsearchConfig()
	apiCfg := client.LoadAPIConfig()

	// Validasi konfigurasi
	if esCfg.URL == "" || esCfg.Index == "" || apiCfg.URL == "" || apiCfg.Username == "" {
		log.Fatal("Konfigurasi ELASTICSEARCH_SERVER_URL, ELASTICSEARCH_INDEX_NAME, API_SERVER_URL, atau API_SERVER_USER tidak boleh kosong.")
	}

	// Membuat client Elasticsearch
	esClient, err := client.NewElasticsearchClient(esCfg)
	if err != nil {
		log.Fatalf("Gagal membuat client Elasticsearch: %v", err)
	}
	log.Println("Berhasil terhubung ke Elasticsearch.")

	// Membuat client API
	apiClient := client.NewAPIClient(apiCfg)
	log.Println("Client API berhasil dibuat.")

	// Menjalankan proses utama
	automation.DeleteOldComputers(esClient, apiClient)
}
