package main

import "testing"

func TestNotFreeRecognizesClaimOffers(t *testing.T) {
	purchaseType := "Claim"
	if notFree([]*Purchase{{PurchaseType: &purchaseType}}) {
		t.Fatal("Claim offer without a discount should be recognized as free")
	}
}

func TestNotFreeRecognizesZeroPriceOffers(t *testing.T) {
	price := float64(0)
	if notFree([]*Purchase{{Price: &Price{DecimalPrice: &price}}}) {
		t.Fatal("zero-price offer should be recognized as free")
	}
}

func TestNotFreeRejectsPaidOffers(t *testing.T) {
	purchaseType := "Purchase"
	price := 4.99
	if !notFree([]*Purchase{{PurchaseType: &purchaseType, Price: &Price{DecimalPrice: &price}}}) {
		t.Fatal("paid offer should not be recognized as free")
	}
}

func TestNotFreePreservesFullDiscountOffers(t *testing.T) {
	discount := "-100%"
	if notFree([]*Purchase{{Discount: &Discount{DiscountAmountDisplay: &discount}}}) {
		t.Fatal("full-discount offer should be recognized as free")
	}
}

func TestIsFreeGameModule(t *testing.T) {
	freeGameType := "freeGame"
	featuredType := "featured"
	tests := []struct {
		name   string
		module *DiscoverModule
		want   bool
	}{
		{name: "weekly free games module", module: &DiscoverModule{Type: &freeGameType}, want: true},
		{name: "featured module", module: &DiscoverModule{Type: &featuredType}, want: false},
		{name: "missing module type", module: &DiscoverModule{}, want: false},
		{name: "nil module", module: nil, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isFreeGameModule(test.module); got != test.want {
				t.Fatalf("isFreeGameModule() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestDarkMeadowPayloadIsParsedAsFreeGame(t *testing.T) {
	body := `{
		"data": [{
			"type": "freeGame",
			"offers": [{
				"offerId": "ee3b1ca0d44f45fb8bb4bd5474e13103",
				"sandboxId": "83a179f69bab4e2c83b8fc9b09c23f07",
				"content": {
					"catalogItemId": "e224fa6a56c947368af9e52a19c11874",
					"mapping": {"slug": "the-dark-meadow-android-a2569a"},
					"title": "The Dark Meadow",
					"purchase": [{
						"decimalPrice": null,
						"price": {"currencyCode": "USD", "decimalPrice": 0},
						"purchasePayload": {
							"offerId": "ee3b1ca0d44f45fb8bb4bd5474e13103",
							"sandboxId": "83a179f69bab4e2c83b8fc9b09c23f07"
						},
						"purchaseType": "Claim"
					}]
				}
			}]
		}]
	}`

	modules, err := ParsePaginatedDiscoverModules(body)
	if err != nil {
		t.Fatalf("ParsePaginatedDiscoverModules() error = %v", err)
	}
	if len(modules.Data) != 1 {
		t.Fatalf("parsed module count = %d, want 1", len(modules.Data))
	}

	module := modules.Data[0]
	if !isFreeGameModule(module) {
		t.Fatal("The Dark Meadow module was not recognized as a freeGame module")
	}
	offer := module.Offers[0]
	if notFree(offer.Content.Purchase) {
		t.Fatal("The Dark Meadow Claim purchase was not recognized as free")
	}
	if got := getSandboxID(offer); got != "83a179f69bab4e2c83b8fc9b09c23f07" {
		t.Fatalf("getSandboxID() = %q, want %q", got, "83a179f69bab4e2c83b8fc9b09c23f07")
	}
}
