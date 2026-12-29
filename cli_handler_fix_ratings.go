package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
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

	for i := range entries {
		entry := entries[i]

		currentRating, _ := entry["epicRating"].(float64)
		if currentRating > 0 {
			searchKey, _ := entry["sandboxId"].(string)
			if searchKey != "" && searchKey != "TODO" && searchKey != "d5241c76f178492ea1540fce45616757" {
				continue
			}
		}

		searchKey, _ := entry["sandboxId"].(string)
		if searchKey == "" || searchKey == "TODO" || searchKey == "d5241c76f178492ea1540fce45616757" {
			mappingSlug, _ := entry["mappingSlug"].(string)
			if mappingSlug == "" {
				mappingSlug, _ = entry["productSlug"].(string)
			}
			if mappingSlug == "" {
				storeLink, _ := entry["epicStoreLink"].(string)
				if marker := "/p/"; strings.Contains(storeLink, marker) {
					mappingSlug = storeLink[strings.Index(storeLink, marker)+len(marker):]
					mappingSlug = strings.Trim(mappingSlug, "/")
				}
			}
			if mappingSlug != "" && mappingSlug != "[]" {
				mapping, err := GetMappingByPageSlug(mappingSlug)
				if err == nil {
					resolved := mapping.Data.StorePageMapping.Mapping.SandboxId
					if resolved != "" {
						entry["sandboxId"] = resolved
						searchKey = resolved
						if entry["mappingSlug"] == "" {
							entry["mappingSlug"] = mapping.Data.StorePageMapping.Mapping.PageSlug
						}
					}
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
