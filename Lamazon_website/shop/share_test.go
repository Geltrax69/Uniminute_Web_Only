package shop

import (
	"testing"

	"lamazon/website/backend"
)

func TestStoreLink(t *testing.T) {
	shops := []backend.Shop{{Name: "Lalit Computer Tech."}, {Name: "PURE BITES"}, {Name: "A&B"}, {Name: "a b"}, {Name: "चाय घर"}, {Name: "!!!"}}
	for name, want := range map[string]string{
		"Lalit Computer Tech.": "/s/lalit-computer-tech",
		"PURE BITES":           "/s/pure-bites",
		"A&B":                  "/store/A&B", // same slug as "a b": keep the full link
		"a b":                  "/store/a%20b",
		"!!!":                  "/store/%21%21%21",
		"Not listed":           "/store/Not%20listed",
	} {
		if got := StoreLink(shops, name); got != PublicOrigin+want {
			t.Errorf("StoreLink(%q) = %q, want %q", name, got, want)
		}
	}
	if s, ok := StoreBySlug(shops, StoreSlug("चाय घर")); !ok || s.Name != "चाय घर" {
		t.Error("a Hindi name did not round trip")
	}
	if _, ok := StoreBySlug(shops, "a-b"); ok {
		t.Error("an ambiguous slug opened one of two shops")
	}
}
