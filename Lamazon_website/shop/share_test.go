package shop

import (
	"strconv"
	"strings"
	"testing"

	"lamazon/website/backend"
)

func TestStoreLink(t *testing.T) {
	shops := []backend.Shop{{Name: "Lalit Computer Tech."}, {Name: "A&B"}, {Name: "a b"}, {Name: "चाय घर"}, {Name: "!!!"}}
	for _, s := range shops {
		link := StoreLink(shops, s.Name)
		code := strings.TrimPrefix(link, ShortOrigin+"/s/")
		if len(code) != storeCode {
			t.Fatalf("StoreLink(%q) = %q, want a short link", s.Name, link)
		}
		if got, ok := StoreByCode(shops, code); !ok || got.Name != s.Name {
			t.Errorf("%q opened %q", link, got.Name)
		}
	}
	// Links shared before codes existed.
	if s, ok := StoreByCode(shops, "lalit-computer-tech"); !ok || s.Name != "Lalit Computer Tech." {
		t.Error("an older shop link stopped working")
	}
	if _, ok := StoreByCode(shops, "a-b"); ok {
		t.Error("an ambiguous slug opened one of two shops")
	}
	if got := StoreLink(shops, "Not listed"); got != PublicOrigin+"/store/Not%20listed" {
		t.Errorf("unlisted store: %q", got)
	}
	// Printed QR codes hold these: changing how codes are made breaks them.
	if got := StoreCode("PURE BITES"); got != "svgk52" {
		t.Errorf("StoreCode changed: %q", got)
	}
}

func TestProductLink(t *testing.T) {
	var products []backend.Product
	seen := map[string]bool{}
	for i := range 5000 {
		p := backend.Product{ID: "item-" + strconv.Itoa(i), PublicID: "ref" + strconv.Itoa(i)}
		products = append(products, p)
		seen[ProductCode(p)] = true
	}
	if len(seen) != len(products) {
		t.Errorf("%d products share a code", len(products)-len(seen))
	}
	want := products[42]
	renamed := want
	renamed.Name, renamed.Price = "New name", 99
	if ProductLink(renamed) != ProductLink(want) {
		t.Error("renaming a product changed its link")
	}
	if got, ok := ProductByCode(products, ProductCode(want)); !ok || got.ID != want.ID {
		t.Errorf("code opened %q", got.ID)
	}
	if got := ProductLink(backend.Product{ID: "item-1@Other", PublicID: "ref"}); !strings.Contains(got, "/p/ref@Other") {
		t.Errorf("another vendor's offer lost its vendor: %q", got)
	}
}
