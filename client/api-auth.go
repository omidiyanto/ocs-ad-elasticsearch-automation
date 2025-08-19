// client/api-auth.go
package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// APIConfig menyimpan konfigurasi koneksi API Server
type APIConfig struct {
	URL      string
	Username string
	Password string
}

// APIClient adalah client untuk koneksi ke API Server
type APIClient struct {
	Client *http.Client
	Config APIConfig
	Token  string
}

// Struct untuk response dari API login
type AuthResponse struct {
	Token string `json:"token"`
}

// LoadAPIConfig memuat konfigurasi API dari environment variables
func LoadAPIConfig() APIConfig {
	return APIConfig{
		URL:      os.Getenv("API_SERVER_URL"),
		Username: os.Getenv("API_SERVER_USER"),
		Password: os.Getenv("API_SERVER_PASS"),
	}
}

// NewAPIClient membuat instance baru dari APIClient
func NewAPIClient(cfg APIConfig) *APIClient {

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: tr,
	}
	return &APIClient{
		Client: client,
		Config: cfg,
	}
}

// Authenticate melakukan otentikasi ke API server dan menyimpan token
func (c *APIClient) Authenticate() error {
	// Asumsi endpoint login adalah /api/auth-token
	// Sesuaikan jika endpointnya berbeda
	loginURL := c.Config.URL + "/api/auth-token"

	payload := map[string]string{
		"username": c.Config.Username,
		"password": c.Config.Password,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal membuat payload login: %v", err)
	}

	req, err := http.NewRequest("POST", loginURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("gagal membuat request login: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal melakukan request login ke %s: %v", loginURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("gagal otentikasi, status code: %d, response: %s", resp.StatusCode, string(body))
	}

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return fmt.Errorf("gagal decode response token: %v", err)
	}

	if authResp.Token == "" {
		return fmt.Errorf("token tidak ditemukan di response login")
	}

	c.Token = authResp.Token
	log.Println("Berhasil otentikasi dan mendapatkan token.")
	return nil
}

// DeleteComputer mengirim request untuk menghapus komputer berdasarkan nama
func (c *APIClient) DeleteComputer(computerName string) error {
	if c.Token == "" {
		return fmt.Errorf("tidak ada token otentikasi, panggil Authenticate() terlebih dahulu")
	}

	deleteURL := c.Config.URL + "/api/delete-computer"
	payload := map[string]string{
		"name": computerName,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal membuat payload delete untuk %s: %v", computerName, err)
	}

	req, err := http.NewRequest("POST", deleteURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("gagal membuat request delete untuk %s: %v", computerName, err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.Client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal melakukan request delete untuk %s: %v", computerName, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusOK {
		log.Printf("✓ Berhasil menghapus %s. Response: %s\n", computerName, string(body))
		return nil
	} else if resp.StatusCode == http.StatusNotFound {
		log.Printf("! Gagal menghapus %s (Not Found). Response: %s\n", computerName, string(body))
		// Kita return nil karena 'Not Found' bukanlah error fatal, proses bisa lanjut.
		return nil
	}

	return fmt.Errorf("gagal menghapus %s, status code: %d, response: %s", computerName, resp.StatusCode, string(body))
}
