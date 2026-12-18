package main

import (
	"errors"
	"fmt"
	"os"
	"time"
)

func getGames(url string) (*PaginatedDiscoverModules, error) {
	result, err := HttpGetPaginatedDiscoverModules(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching discover modules: %v\n", err)
		return nil, err
	}

	// has non-empty string
	if len(result) > 0 {
		parsedDiscoverModules, err := ParsePaginatedDiscoverModules(result)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing discover modules: %v\n", err)
			return nil, err
		}

		return parsedDiscoverModules, nil
	} else {
		return nil, errors.New("empty response body")
	}
}

func notFree(purchases []*Purchase) bool {
	for _, purchase := range purchases {
		if purchase == nil {
			continue
		}

		if purchase.PurchaseType != nil && *purchase.PurchaseType == "Claim" {
			return false
		}

		if purchase.Price != nil && purchase.Price.DecimalPrice != nil && *purchase.Price.DecimalPrice == 0 {
			return false
		}

		if purchase.Discount != nil && purchase.Discount.DiscountAmountDisplay != nil && *purchase.Discount.DiscountAmountDisplay == "-100%" {
			return false
		}
	}

	return true
}

func isFreeGameModule(module *DiscoverModule) bool {
	return module != nil && module.Type != nil && *module.Type == "freeGame"
}

func getSandboxID(offer *Offer) string {
	if offer == nil {
		return ""
	}
	if offer.SandboxID != nil && *offer.SandboxID != "" {
		return *offer.SandboxID
	}
	if offer.Content == nil {
		return ""
	}
	for _, purchase := range offer.Content.Purchase {
		if purchase != nil && purchase.PurchasePayload != nil && purchase.PurchasePayload.SandboxID != nil {
			return *purchase.PurchasePayload.SandboxID
		}
	}
	return ""
}

func getFreeGames(url string, platform string) ([]FreeGameEntry, error) {
	games, err := getGames(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get games: %v\n", err)
		return nil, err
	}

	if games == nil {
		return nil, errors.New("nil PaginatedDiscoverModules")
	}

	var freeGames = []FreeGameEntry{}
	for _, game := range games.Data {
		if !isFreeGameModule(game) {
			continue
		}

		if game.Offers == nil {
			continue
		}
		for _, offer := range game.Offers {
			if offer.Content == nil {
				continue
			}

			if offer.Content.Mapping == nil || offer.Content.Mapping.Slug == nil {
				continue
			}

			if offer.Content.Title == nil {
				continue
			}

			if notFree(offer.Content.Purchase) {
				continue
			}

			slugId := offer.Content.Mapping.Slug
			freeGame := FreeGameEntry{}
			freeGame.EpicStoreLink = "https://store.epicgames.com/en-US/p/" + *slugId
			freeGame.MappingSlug = *slugId
			freeGame.ProductSlug = *slugId
			freeGame.UrlSlug = *slugId
			freeGame.SandboxId = getSandboxID(offer)
			if offer.Content.CatalogItemID != nil {
				freeGame.EpicId = *offer.Content.CatalogItemID
			}
			freeGame.Platform = platform
			freeGame.GameTitle = *offer.Content.Title
			now := time.Now()
			formatted := now.Format("2006-01-02")
			freeGame.FreeDate = formatted

			freeGames = append(freeGames, freeGame)
		}
	}

	return freeGames, nil
}

func FreeMobileGames() (*FreeGames, error) {

	var allFreeGames = []FreeGameEntry{}

	androidGames, err := getFreeGames(PaginatedDiscoverModulesAndroidURL, "android")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error retrieving free android games: %v\n", err)
		return nil, err
	}
	iosGames, err := getFreeGames(PaginatedDiscoverModulesIosURL, "ios")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error retrieving free ios games: %v\n", err)
		return nil, err
	}

	allFreeGames = append(allFreeGames, androidGames...)
	allFreeGames = append(allFreeGames, iosGames...)

	result := FreeGames{}
	result.ThisWeek = allFreeGames

	return &result, nil
}
