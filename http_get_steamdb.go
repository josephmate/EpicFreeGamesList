package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type steamSearchResponse struct {
	Total int `json:"total"`
	Items []struct {
		Type string `json:"type"`
		Name string `json:"name"`
		ID   int    `json:"id"`
	} `json:"items"`
}

type steamReviewsResponse struct {
	Success      int `json:"success"`
	QuerySummary struct {
		TotalPositive int `json:"total_positive"`
		TotalReviews  int `json:"total_reviews"`
	} `json:"query_summary"`
}

var steamReviewSummaryPattern = regexp.MustCompile(`(?i)([0-9]{1,3})%\s+of\s+the\s+([0-9][0-9,]*)\s+user reviews for this game are positive`)

func fetchSteamJSON(rawURL string, out interface{}) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", "https://store.steampowered.com/")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	fmt.Printf("Steam HTTP response: status=%d contentType=%q bodyBytes=%d url=%q\n", resp.StatusCode, resp.Header.Get("Content-Type"), len(data), resp.Request.URL.String())
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	if resp.Request.URL.Path == "/" || !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "json") {
		preview := strings.TrimSpace(string(data))
		if len(preview) > 300 {
			preview = preview[:300]
		}
		return fmt.Errorf("response is not JSON (finalURL=%s bodyPreview=%q)", resp.Request.URL.String(), preview)
	}
	return json.Unmarshal(data, out)
}

func fetchSteamReviewSummary(appID int) (totalPositive int, totalReviews int, err error) {
	pageURL := fmt.Sprintf("https://store.steampowered.com/app/%d/?l=english&cc=US", appID)
	req, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Referer", "https://store.steampowered.com/")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("steam app page fetch failed: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, 0, fmt.Errorf("steam app page read failed: %w", err)
	}

	fmt.Printf("Steam app page HTTP response: status=%d contentType=%q bodyBytes=%d url=%q\n", resp.StatusCode, resp.Header.Get("Content-Type"), len(data), resp.Request.URL.String())
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, 0, fmt.Errorf("steam app page returned HTTP status %d", resp.StatusCode)
	}

	match := steamReviewSummaryPattern.FindStringSubmatch(string(data))
	if len(match) != 3 {
		preview := strings.TrimSpace(string(data))
		if len(preview) > 300 {
			preview = preview[:300]
		}
		return 0, 0, fmt.Errorf("steam app page did not contain a review summary (finalURL=%s bodyPreview=%q)", resp.Request.URL.String(), preview)
	}

	percent, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid Steam review percentage %q: %w", match[1], err)
	}
	totalReviews, err = strconv.Atoi(strings.ReplaceAll(match[2], ",", ""))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid Steam review count %q: %w", match[2], err)
	}
	totalPositive = int(math.Round(float64(totalReviews) * float64(percent) / 100))
	fmt.Printf("Steam app page review summary: %d%% of %d reviews (fallback positive estimate=%d)\n", percent, totalReviews, totalPositive)
	return totalPositive, totalReviews, nil
}

// steamDBRatingFormula computes the SteamDB rating from review counts.
// Formula: Rating = ReviewScore - (ReviewScore - 0.5) * 2^(-log10(TotalReviews + 1))
// Returns a percentage (0–100), rounded to 2 decimal places.
func steamDBRatingFormula(totalPositive, totalReviews int) float64 {
	if totalReviews == 0 {
		return 0
	}
	reviewScore := float64(totalPositive) / float64(totalReviews)
	raw := reviewScore - (reviewScore-0.5)*math.Pow(2, -math.Log10(float64(totalReviews)+1))
	return math.Round(raw*10000) / 100
}

// GetSteamDBRating searches Steam for gameTitle, picks the best-matching app,
// fetches its review summary, and returns the SteamDB-style rating (0–100 percentage)
// along with the Steam App ID. Returns (0, 0, nil) if no match is found.
func GetSteamDBRating(gameTitle string) (rating float64, steamAppID int, err error) {
	searchURL := "https://store.steampowered.com/api/storesearch?term=" + url.QueryEscape(gameTitle) + "&l=english&cc=US"
	fmt.Println("Steam search URL:", searchURL)

	var searchResult steamSearchResponse
	if err = fetchSteamJSON(searchURL, &searchResult); err != nil {
		return 0, 0, fmt.Errorf("steam search failed: %w", err)
	}
	fmt.Printf("Steam search: %d results\n", searchResult.Total)

	// Find best app match by bigram similarity (reuses bigramSim from http_get_metacritic.go).
	// Only consider type=="app" to exclude soundtracks, videos, etc.
	normalizedTitle := strings.ToLower(strings.TrimSpace(gameTitle))
	primaryT := strings.ToLower(primaryTitle(gameTitle))
	bestID := 0
	bestScore := -1.0
	for _, item := range searchResult.Items {
		if item.Type != "app" {
			continue
		}
		candidate := strings.ToLower(item.Name)
		// Exact match (full title or primary title) wins immediately.
		if candidate == normalizedTitle || candidate == primaryT {
			bestID = item.ID
			bestScore = 1.0
			fmt.Printf("Steam exact match: %q (appID=%d)\n", item.Name, item.ID)
			break
		}
		score := bigramSim(normalizedTitle, candidate)
		if score > bestScore {
			bestScore = score
			bestID = item.ID
		}
	}

	if bestID == 0 {
		fmt.Println("No Steam app found for:", gameTitle)
		return 0, 0, nil
	}
	if bestScore < 1.0 {
		fmt.Printf("Steam fuzzy match: appID=%d (score=%.3f)\n", bestID, bestScore)
	}

	reviewURL := fmt.Sprintf("https://store.steampowered.com/appreviews/%d?json=1&language=all&purchase_type=all&num_per_page=0", bestID)
	fmt.Println("Steam reviews URL:", reviewURL)

	var reviewResult steamReviewsResponse
	if err = fetchSteamJSON(reviewURL, &reviewResult); err != nil {
		fmt.Printf("Steam reviews API unavailable; trying Steam app page fallback: %v\n", err)
		totalPositive, totalReviews, fallbackErr := fetchSteamReviewSummary(bestID)
		if fallbackErr != nil {
			return 0, bestID, fmt.Errorf("steam reviews fetch failed: %v; app page fallback failed: %w", err, fallbackErr)
		}
		rating = steamDBRatingFormula(totalPositive, totalReviews)
		fmt.Printf("SteamDB Rating (app page fallback): %.2f%%\n", rating)
		return rating, bestID, nil
	}
	if reviewResult.Success != 1 {
		fmt.Println("Steam reviews API returned failure")
		return 0, bestID, nil
	}

	totalPositive := reviewResult.QuerySummary.TotalPositive
	totalReviews := reviewResult.QuerySummary.TotalReviews
	fmt.Printf("Reviews: %d positive / %d total\n", totalPositive, totalReviews)

	if totalReviews == 0 {
		fmt.Println("No reviews found")
		return 0, bestID, nil
	}

	rating = steamDBRatingFormula(totalPositive, totalReviews)
	fmt.Printf("SteamDB Rating: %.2f%%\n", rating)
	return rating, bestID, nil
}
