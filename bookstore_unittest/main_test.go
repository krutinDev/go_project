package main

import (
	"strings"
	"testing"
)

func newTestBook(price, stock int) Book {
	return Book{
		ID:         "bk-test",
		Title:      "The Go Programming Journey",
		Author:     "Jane Doe",
		PriceCents: price,
		InStock:    stock,
		Dimensions: Dimensions{WidthCM: 15, HeightCM: 23, DepthCM: 3},
		Publisher:  Publisher{Name: "Gopher Press", Country: "USA"},
	}
}

func TestPriceWithTax(t *testing.T) {
	tests := []struct {
		name       string
		priceCents int
		taxPct     float64
		want       int
	}{
		{"no tax", 100, 0, 100},
		{"twenty percent", 100, 20, 120},
		{"rounds half up", 1, 50, 2},
		{"fractional tax 7.5%", 1999, 7.5, 2149},
		{"negative tax", 100, -10, 90},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newTestBook(tc.priceCents, 10)
			got := b.PriceWithTax(tc.taxPct)
			if got != tc.want {
				t.Fatalf("PriceWithTax(%v) = %d, want %d", tc.taxPct, got, tc.want)
			}
		})
	}
}

func TestApplyDiscount(t *testing.T) {
	tests := []struct {
		name           string
		startPrice     int
		discountPct    float64
		wantPriceCents int
	}{
		{"10 percent", 1000, 10, 900},
		{"100 percent to zero", 1000, 100, 0},
		{"over 100 percent floors to zero", 1000, 150, 0},
		{"negative discount ignored", 1000, -5, 1000},
		{"fractional 12.5%", 1599, 12.5, 1399},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newTestBook(tc.startPrice, 10)
			b.ApplyDiscount(tc.discountPct)
			if b.PriceCents != tc.wantPriceCents {
				t.Fatalf("ApplyDiscount(%v): price = %d, want %d",
					tc.discountPct, b.PriceCents, tc.wantPriceCents)
			}
		})
	}
}

func TestSell(t *testing.T) {
	tests := []struct {
		name       string
		startStock int
		qty        int
		wantErr    bool
		wantStock  int
	}{
		{"sell normally", 10, 2, false, 8},
		{"sell exactly all", 5, 5, false, 0},
		{"zero qty error", 3, 0, true, 3},
		{"negative qty error", 3, -1, true, 3},
		{"not enough stock error", 3, 4, true, 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newTestBook(1599, tc.startStock)
			err := b.Sell(tc.qty)

			if tc.wantErr && err == nil {
				t.Fatalf("Sell(%d) expected error, got nil", tc.qty)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("Sell(%d) unexpected error: %v", tc.qty, err)
			}
			if b.InStock != tc.wantStock {
				t.Fatalf("after Sell(%d) stock = %d, want %d", tc.qty, b.InStock, tc.wantStock)
			}
		})
	}
}

func TestStringContainsKeyFields(t *testing.T) {
	b := newTestBook(1599, 10)
	s := b.String()
	wantSnippets := []string{
		"Book[", b.ID, b.Title, b.Author, "price: 1599", "stock: 10", b.Publisher.Name,
	}
	for _, w := range wantSnippets {
		if !strings.Contains(s, w) {
			t.Fatalf("String() must contain %q; got: %q", w, s)
		}
	}
}
