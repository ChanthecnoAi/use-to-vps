package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const githubAPIURL = "https://api.github.com"

type Installation struct {
	ID    int64 `json:"id"`
	AppID int64 `json:"app_id"`
}

type InstallationToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func ValidateInstallation(config *Config, installationID int64) error {
	if installationID <= 0 {
		return fmt.Errorf("installation ID tidak valid")
	}

	appJWT, err := GenerateAppJWT(config)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodGet,
		githubAPIURL+"/app/installations/"+strconv.FormatInt(installationID, 10),
		nil,
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal memvalidasi instalasi GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("validasi instalasi gagal: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var installation Installation
	if err := json.NewDecoder(resp.Body).Decode(&installation); err != nil {
		return fmt.Errorf("gagal membaca data instalasi: %w", err)
	}

	if installation.ID != installationID {
		return fmt.Errorf("installation ID tidak cocok")
	}

	if installation.AppID != config.AppID {
		return fmt.Errorf("instalasi bukan milik GitHub App ini")
	}

	return nil
}

// CreateInstallationToken membuat token dengan seluruh izin App.
func CreateInstallationToken(config *Config, installationID int64) (*InstallationToken, error) {
	return requestInstallationToken(config, installationID, nil)
}

// CreateRepoReadToken membuat token berumur pendek yang hanya boleh membaca
// isi (contents) satu repository. Dipakai untuk git clone saat deploy.
func CreateRepoReadToken(config *Config, installationID int64, repositoryName string) (*InstallationToken, error) {
	body := map[string]any{
		"repositories": []string{repositoryName},
		"permissions":  map[string]string{"contents": "read"},
	}

	return requestInstallationToken(config, installationID, body)
}

func requestInstallationToken(config *Config, installationID int64, payload any) (*InstallationToken, error) {
	if err := ValidateInstallation(config, installationID); err != nil {
		return nil, err
	}

	appJWT, err := GenerateAppJWT(config)
	if err != nil {
		return nil, err
	}

	var reader io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}

	endpoint := githubAPIURL + "/app/installations/" +
		strconv.FormatInt(installationID, 10) + "/access_tokens"

	req, err := http.NewRequest(http.MethodPost, endpoint, reader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal meminta installation token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("pembuatan token gagal: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var token InstallationToken
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, fmt.Errorf("gagal membaca installation token: %w", err)
	}

	if token.Token == "" {
		return nil, fmt.Errorf("GitHub tidak memberikan installation token")
	}

	return &token, nil
}
