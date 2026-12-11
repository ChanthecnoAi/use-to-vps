package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Repository struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	HTMLURL       string `json:"html_url"`
	CloneURL      string `json:"clone_url"`
	DefaultBranch string `json:"default_branch"`
	Description   string `json:"description"`
	Language      string `json:"language"`
}

func ListRepositories(config *Config, installationID int64) ([]Repository, error) {
	token, err := CreateInstallationToken(config, installationID)
	if err != nil {
		return nil, err
	}

	endpoint := "https://api.github.com/installation/repositories?per_page=100"

	var repositories []Repository

	for endpoint != "" {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+token.Token)
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

		client := &http.Client{Timeout: 20 * time.Second}

		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil repository GitHub: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("GitHub API mengembalikan HTTP %d", resp.StatusCode)
		}

		var result struct {
			Repositories []Repository `json:"repositories"`
		}

		err = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if err != nil {
			return nil, fmt.Errorf("gagal membaca daftar repository: %w", err)
		}

		repositories = append(repositories, result.Repositories...)

		endpoint = nextPage(resp.Header.Get("Link"))
	}

	return repositories, nil
}

// nextPage mengembalikan URL halaman berikutnya dari header Link GitHub.
// URL hanya diterima jika https://api.github.com, karena installation token
// ikut dikirim ke URL tersebut.
func nextPage(linkHeader string) string {
	for _, part := range strings.Split(linkHeader, ",") {
		sections := strings.Split(part, ";")
		if len(sections) < 2 {
			continue
		}

		target := strings.TrimSpace(sections[0])
		if len(target) < 3 || target[0] != '<' || target[len(target)-1] != '>' {
			continue
		}
		target = target[1 : len(target)-1]

		for _, attribute := range sections[1:] {
			if strings.TrimSpace(attribute) != `rel="next"` {
				continue
			}

			parsed, err := url.Parse(target)
			if err != nil || parsed.Scheme != "https" || parsed.Host != "api.github.com" {
				return ""
			}
			return target
		}
	}

	return ""
}
