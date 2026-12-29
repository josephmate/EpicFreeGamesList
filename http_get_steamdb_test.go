package main

import (
	"math"
	"testing"
)

func TestSteamReviewSummaryPattern(t *testing.T) {
	html := `data-tooltip-html="84% of the 18,059 user reviews for this game are positive"`
	match := steamReviewSummaryPattern.FindStringSubmatch(html)
	if len(match) != 3 {
		t.Fatalf("expected review summary match, got %#v", match)
	}
	if match[1] != "84" || match[2] != "18,059" {
		t.Fatalf("unexpected match: %#v", match)
	}
}

func TestSteamDBRatingFormula(t *testing.T) {
	rating := steamDBRatingFormula(840, 1000)
	if math.Abs(rating-79.75) > 0.01 {
		t.Fatalf("unexpected rating: got %.2f", rating)
	}
}
