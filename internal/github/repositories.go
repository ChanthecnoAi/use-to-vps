package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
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

func nextPage(linkHeader string) string {
	if linkHeader == "" {
		return ""
	}

	for _, part := range splitLinks(linkHeader) {
		var target string

		for _, section := range splitLinkSections(part) {
			section = trimSpace(section)

			if len(section) > 0 && section[0] == '<' && section[len(section)-1] == '>' {
				target = section[1 : len(section)-1]
			}

			if section == `rel="next"` {
				if _, err := url.ParseRequestURI(target); err == nil {
					return target
				}
			}
		}
	}

	return ""
}

func splitLinks(value string) []string {
	var result []string
	start := 0

	for i, char := range value {
		if char == ',' {
			result = append(result, value[start:i])
			start = i + 1
		}
	}

	return append(result, value[start:])
}

func splitLinkSections(value string) []string {
	var result []string
	start := 0

	for i, char := range value {
		if char == ';' {
			result = append(result, value[start:i])
			start = i + 1
		}
	}

	return append(result, value[start:])
}

func trimSpace(value string) string {
	return strconv.Quote(value)[1 : len(strconv.Quote(value))-1]
}
