package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

/*
	{
	  "epicId": "5d921696022d4bbe850c76be8c9bc98f",
	  "epicStoreLink": "https://store.epicgames.com/en-US/p/sunless-sea",
	  "freeDate": "2021-02-25",
	  "gameTitle": "Sunless Sea",
	  "mappingSlug": "sunless-sea",
	  "productSlug": "sunless-sea",
	  "sandboxId": "f672c20984f04f69936e6057feefe3d1",
	  "urlSlug": "rheniumgeneralaudience"
	},
*/
type GameEntryWithSearch struct {
	EpicId        string `json:"epicId"`
	EpicStoreLink string `json:"epicStoreLink"`
	FreeDate      string `json:"freeDate"`
	GameTitle     string `json:"gameTitle"`
	MappingSlug   string `json:"mappingSlug"`
	ProductSlug   string `json:"productSlug"`
	SandboxId     string `json:"sandboxId"`
	UrlSlug       string `json:"urlSlug"`
}

type SearchResponse struct {
	Data struct {
		Catalog struct {
			SearchStore struct {
				Elements []struct {
					UrlSlug     string `json:"urlSlug"`
					ProductSlug string `json:"productSlug"`
					Id          string `json:"id"`
					Namespace   string `json:"namespace"`
					CatalogNs   struct {
						Mappings []struct {
							PageSlug string `json:"pageSlug"`
						} `json:"mappings"`
					} `json:"catalogNs"`
				} `json:"elements"`
			} `json:"searchStore"`
		} `json:"Catalog"`
	} `json:"data"`
}

func normalizeGameTitle(title string) string {
	title = strings.ToLower(strings.TrimSpace(title))
	title = strings.ReplaceAll(title, "&", "and")
	title = strings.NewReplacer(":", "", ".", "", "-", " ", "_", " ").Replace(title)
	return strings.Join(strings.Fields(title), " ")
}

var epicHexIDPattern = regexp.MustCompile(`(?i)[0-9a-f]{32}`)

func getSandboxIDFromPage(body []byte) string {
	for _, candidate := range epicHexIDPattern.FindAll(body, -1) {
		id := strings.ToLower(string(candidate))
		if id != "d5241c76f178492ea1540fce45616757" {
			return id
		}
	}
	return ""
}

func searchEpicPage(gameTitle string) (GameEntryWithSearch, error) {
	result := GameEntryWithSearch{
		EpicStoreLink: "TODO",
		FreeDate:      "TODO",
		GameTitle:     gameTitle,
		EpicId:        "TODO",
		UrlSlug:       "TODO",
		ProductSlug:   "TODO",
		MappingSlug:   "TODO",
		SandboxId:     "TODO",
	}

	pageSlug := normalizeGameTitle(gameTitle)
	pageSlug = strings.ReplaceAll(pageSlug, " ", "-")
	req, err := http.NewRequest(http.MethodGet, "https://store.epicgames.com/en-US/p/"+pageSlug, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/107.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("Epic store page returned status %d", resp.StatusCode)
	}

	result.MappingSlug = pageSlug
	result.ProductSlug = pageSlug
	result.UrlSlug = pageSlug
	result.EpicStoreLink = "https://store.epicgames.com/en-US/p/" + pageSlug
	result.SandboxId = getSandboxIDFromPage(body)
	if result.SandboxId == "" {
		result.SandboxId = "TODO"
	}
	return result, nil
}

func SearchGameEntries(gameTitle string) (GameEntryWithSearch, error) {
	resp, err := http.Get("https://store-site-backend-static-ipv4.ak.epicgames.com/freeGamesPromotions?locale=en-US&country=CA&allowCountries=CA")
	if err != nil {
		fmt.Println("Error making HTTP request:", err)
		return GameEntryWithSearch{}, err
	}
	defer resp.Body.Close()

	// Read the response body
	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response:", err)
		return GameEntryWithSearch{}, err
	}

	var response FreeGameResponse
	if err := json.Unmarshal(responseData, &response); err != nil {
		fmt.Println("Error parsing response JSON:", err)
		fmt.Println("Error parsing response JSON:", string(responseData))
		return GameEntryWithSearch{}, err
	}

	modifiedEntry := GameEntryWithSearch{
		EpicStoreLink: "TODO",
		FreeDate:      "TODO",
		GameTitle:     gameTitle,
		EpicId:        "TODO",
		UrlSlug:       "TODO",
		ProductSlug:   "TODO",
		MappingSlug:   "TODO",
		SandboxId:     "TODO",
	}

	targetTitle := normalizeGameTitle(gameTitle)
	for _, element := range response.Data.Catalog.SearchStore.Elements {
		if normalizeGameTitle(element.Title) != targetTitle {
			continue
		}
		modifiedEntry.EpicId = element.Id
		mapping := element.CatalogNs.Mappings
		if len(mapping) > 0 {
			modifiedEntry.EpicStoreLink = "https://store.epicgames.com/en-US/p/" + mapping[0].PageSlug
			modifiedEntry.MappingSlug = mapping[0].PageSlug
		} else if strings.TrimSpace(element.ProductSlug) != "" {
			modifiedEntry.EpicStoreLink = "https://store.epicgames.com/en-US/p/" + strings.TrimSuffix(element.ProductSlug, "/home")
		} else if strings.TrimSpace(element.UrlSlug) != "" {
			// urlSlug is the last resort since some times is had made up data.
			modifiedEntry.EpicStoreLink = "https://store.epicgames.com/en-US/p/" + element.UrlSlug
		} else {
			fmt.Println("Did not have pageSlug at all")
		}

		modifiedEntry.UrlSlug = element.UrlSlug
		modifiedEntry.ProductSlug = element.ProductSlug
		modifiedEntry.SandboxId = getRealSandboxID(element)
		return modifiedEntry, nil
	}

	return searchEpicPage(gameTitle)
}
