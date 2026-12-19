package ninjacrm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	DefaultEndpoint           = "/api/v1/leads"
	DefaultCategoriesEndpoint = "/api/v1/categories"
)

var defaultHTTPClient = &http.Client{Timeout: 10 * time.Second}

// Category represents a category item returned by the NinjaCRM REST API.
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Lead represents a lead item returned by the NinjaCRM REST API.
type Lead struct {
	ID         int    `json:"id"`
	CategoryID int    `json:"category_id"`
	Status     string `json:"status"`
}

// StageCount holds the number of leads in a specific stage.
type StageCount struct {
	Stage string
	Count int
}

// CategorySummary holds aggregated lead counts for a single category.
type CategorySummary struct {
	Category string
	Total    int
	Stages   []StageCount
}

// FetchLeads retrieves leads from the unauthenticated NinjaCRM endpoint.
func FetchLeads(baseURL, endpoint string) ([]Lead, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, fmt.Errorf("NINJACRM_REMOTE_URL is not set")
	}

	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultEndpoint
	}
	if !strings.HasPrefix(endpoint, "/") {
		endpoint = "/" + endpoint
	}

	url := strings.TrimRight(baseURL, "/") + endpoint

	resp, err := defaultHTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to request %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, url)
	}

	var leads []Lead
	if err := json.NewDecoder(resp.Body).Decode(&leads); err != nil {
		return nil, fmt.Errorf("failed to decode leads JSON: %w", err)
	}

	return leads, nil
}

// FetchCategories retrieves category ID-to-name mappings from NinjaCRM.
func FetchCategories(baseURL string) (map[int]string, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, fmt.Errorf("NINJACRM_REMOTE_URL is not set")
	}

	url := strings.TrimRight(baseURL, "/") + DefaultCategoriesEndpoint

	resp, err := defaultHTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to request %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, url)
	}

	var categories []Category
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return nil, fmt.Errorf("failed to decode categories JSON: %w", err)
	}

	names := make(map[int]string, len(categories))
	for _, cat := range categories {
		if name := strings.TrimSpace(cat.Name); name != "" {
			names[cat.ID] = name
		}
	}

	return names, nil
}

// SummarizeLeads groups leads by category and counts stages within each category.
// Results are sorted alphabetically by category and stage for stable display.
func SummarizeLeads(leads []Lead, categoryNames map[int]string) ([]CategorySummary, int) {
	grouped := make(map[string]map[string]int)

	for _, lead := range leads {
		cat := "Uncategorized"
		if lead.CategoryID > 0 {
			if name, ok := categoryNames[lead.CategoryID]; ok && name != "" {
				cat = name
			} else {
				cat = fmt.Sprintf("Category %d", lead.CategoryID)
			}
		}
		stage := strings.TrimSpace(lead.Status)
		if stage == "" {
			stage = "Unstaged"
		}

		if grouped[cat] == nil {
			grouped[cat] = make(map[string]int)
		}
		grouped[cat][stage]++
	}

	categories := make([]string, 0, len(grouped))
	for cat := range grouped {
		categories = append(categories, cat)
	}
	sort.Strings(categories)

	summaries := make([]CategorySummary, 0, len(categories))
	total := 0

	for _, cat := range categories {
		stageMap := grouped[cat]
		stageNames := make([]string, 0, len(stageMap))
		for s := range stageMap {
			stageNames = append(stageNames, s)
		}
		sort.Strings(stageNames)

		stages := make([]StageCount, 0, len(stageNames))
		catTotal := 0
		for _, s := range stageNames {
			count := stageMap[s]
			stages = append(stages, StageCount{Stage: s, Count: count})
			catTotal += count
		}

		summaries = append(summaries, CategorySummary{
			Category: cat,
			Total:    catTotal,
			Stages:   stages,
		})
		total += catTotal
	}

	return summaries, total
}
