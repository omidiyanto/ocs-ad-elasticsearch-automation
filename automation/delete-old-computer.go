// automation/delete-old-computer.go
package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"ocs-ad-elasticsearch-automation/client"
	"strings"
)

// Struct untuk mem-parsing response dari Elasticsearch
type SearchResponse struct {
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source struct {
				// PERUBAHAN 1: Menggunakan 'computer_name' sesuai data di Elasticsearch Anda
				ComputerName string `json:"computer_name"`
			} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

// DeleteOldComputers menjalankan proses utama
func DeleteOldComputers(esClient *client.ElasticsearchClient, apiClient *client.APIClient) {
	log.Println("Memulai proses penghapusan komputer lama...")

	// 1. Dapatkan daftar nama komputer dari Elasticsearch
	computerNames, err := getComputersToDelete(esClient)
	if err != nil {
		log.Fatalf("Error saat mengambil data dari Elasticsearch: %v", err)
	}

	if len(computerNames) == 0 {
		log.Println("Tidak ada komputer yang perlu dihapus sesuai kriteria. Proses selesai.")
		return
	}

	log.Printf("Ditemukan %d komputer untuk dihapus.\n", len(computerNames))

	// 2. Lakukan otentikasi ke API server sekali saja
	err = apiClient.Authenticate()
	if err != nil {
		log.Fatalf("Gagal otentikasi ke API Server: %v", err)
	}

	// 3. Looping untuk menghapus setiap komputer
	successCount := 0
	failCount := 0
	for _, name := range computerNames {
		log.Printf("Mencoba menghapus komputer: %s", name)
		err := apiClient.DeleteComputer(name)
		if err != nil {
			log.Printf("ERROR saat menghapus %s: %v", name, err)
			failCount++
		} else {
			successCount++
		}
	}
}

// getComputersToDelete mengambil daftar nama komputer dari Elasticsearch
func getComputersToDelete(esClient *client.ElasticsearchClient) ([]string, error) {
	var query = `
	{
		"query": {
			"bool": {
				"must": [
					{ "term": { "exists_in_ocs": true } },
					{ "term": { "exists_in_ad": false } }
				],
				"filter": [
					{ "range": { "ocs_inactive_duration_days": { "gt": 170 } } }
				]
			}
		},
		"_source": ["computer_name"], 
		"size": 1000
	}`

	var buf bytes.Buffer
	buf.WriteString(query)

	res, err := esClient.Client.Search(
		esClient.Client.Search.WithContext(context.Background()),
		esClient.Client.Search.WithIndex(esClient.Config.Index),
		esClient.Client.Search.WithBody(&buf),
		esClient.Client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("elasticsearch search failed: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			return nil, fmt.Errorf("error parsing the response body: %s", err)
		}
		return nil, fmt.Errorf("elasticsearch error response: %s", e["error"].(map[string]interface{})["reason"])
	}

	var r SearchResponse
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("error parsing the search response: %v", err)
	}

	var names []string
	for _, hit := range r.Hits.Hits {
		if hit.Source.ComputerName != "" {
			cleanName := strings.Split(hit.Source.ComputerName, ".")[0]
			names = append(names, cleanName)
		}
	}

	return names, nil
}
