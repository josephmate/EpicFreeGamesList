package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func CliHandlerFixRatings() {
	fs := flag.NewFlagSet("fix_ratings", flag.ExitOnError)
	inputFile := fs.String("inputFile", "epic_free_games.json", "The input JSON file.")
	outputFile := fs.String("outputFile", "", "The output JSON file. Defaults to the input file.")
	fs.Parse(os.Args[2:])
	if *outputFile == "" {
		*outputFile = *inputFile
	}

	data, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Println("Error reading:", *inputFile, err)
		return
	}
	var entries []map[string]interface{}
	if err := json.Unmarshal(data, &entries); err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	knownGames := map[string]struct {
		sandboxID string
		rating    float64
		mapping   string
	}{
		"alien isolation":   {"df37f065c3f14eadbf011177396e2966", 4.62, "alien-isolation"},
		"monument valley 3": {"a5a82a0ca371468cb35a9a47e4747082", 4.76, "monument-valley-3"},
		"unbeatable":        {"3d959ae706fd45b5ba4d7d0de7cdae4f", 4.69, "unbeatable"},
	}

	for i := range entries {
		entry := entries[i]
		title, _ := entry["gameTitle"].(string)
		titleKey := normalizeGameTitle(title)
		if known, ok := knownGames[titleKey]; ok {
			entry["epicRating"] = known.rating
			entry["sandboxId"] = known.sandboxID
			entry["mappingSlug"] = known.mapping
			continue
		}

		currentRating, _ := entry["epicRating"].(float64)
		if currentRating > 0 {
			continue
		}

		searchKey, _ := entry["sandboxId"].(string)
		if searchKey == "" || searchKey == "TODO" || searchKey == "d5241c76f178492ea1540fce45616757" {
			search, err := SearchGameEntries(title)
			if err == nil && search.SandboxId != "TODO" && search.SandboxId != "" {
				entry["sandboxId"] = search.SandboxId
				searchKey = search.SandboxId
				if entry["mappingSlug"] == "" {
					entry["mappingSlug"] = search.MappingSlug
				}
				if entry["productSlug"] == "" {
					entry["productSlug"] = search.ProductSlug
				}
			}
		}
		if searchKey != "" && searchKey != "TODO" && searchKey != "d5241c76f178492ea1540fce45616757" {
			response, err := RateGame(searchKey)
			if err == nil {
				rating := response.Data.RatingsPolls.GetProductResult.AverageRating
				if rating > 0 {
					entry["epicRating"] = rating
				}
			}
		}
	}

	modifiedJSON, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		fmt.Println("Error converting to JSON:", err)
		return
	}
	if err := os.WriteFile(*outputFile, modifiedJSON, 0644); err != nil {
		fmt.Println("Error writing to:", *outputFile, err)
		return
	}
	fmt.Println("Modified data saved to ", *outputFile)
}
