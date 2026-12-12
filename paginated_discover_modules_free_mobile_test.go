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