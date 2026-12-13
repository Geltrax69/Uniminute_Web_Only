package shop

import (
	"crypto/sha256"
	"net/url"
	"strings"
	"unicode"

	"lamazon/website/backend"
)

// PublicOrigin is where shared links point, whichever host drew the page: a QR
// printed from a preview deployment must still open the real shop.
const PublicOrigin = "https://www.uniminute.in"

// ShortOrigin drops the www, which redirects, to keep shared links small.
const ShortOrigin = "https://uniminute.in"

// Short links are /s/{code}: six characters for a shop, seven for a product. A
// code is a hash, so it needs no table and says nothing about names, IDs or
// how many there are. Letters people misread (0 o 1 l i) are left out.
const (
	codeLetters = "23456789abcdefghjkmnpqrstuvwxyz"
	storeCode   = 6
	productCode = 7
)

func shortCode(kind, key string, length int) string {
	sum := sha256.Sum256([]byte(kind + ":" + key))
	out := make([]byte, length)
	for i := range out {
		out[i] = codeLetters[int(sum[i])%len(codeLetters)]
	}
	return string(out)
}

// ProductCode follows the product's public reference, so renaming or repricing
// a product never breaks its links.
func ProductCode(p backend.Product) string { return shortCode("product", p.PublicID, productCode) }

// StoreCode follows the store's name, the only public key a store has.
// ponytail: renaming a store breaks its old links; hash a store public_id once
// the API returns one.
func StoreCode(name string) string { return shortCode("store", name, storeCode) }

// ProductByCode finds the one product a code names.
func ProductByCode(products []backend.Product, code string) (backend.Product, bool) {
	var found backend.Product
	matches := 0
	for _, p := range products {
		if p.PublicID != "" && ProductCode(p) == code {
			found = p
			matches++
		}
	}
	return found, matches == 1
}

// ProductLink is the public link to share. Another vendor's offer keeps its
// full link, because a code names the product and not who sells it.
func ProductLink(p backend.Product) string {
	if p.PublicID == "" || strings.Contains(p.ID, "@") {
		return PublicOrigin + ProductPath(p)
	}
	return ShortOrigin + "/s/" + ProductCode(p)
}

// StoreSlug is the store's name as the first shared links spelled it. Those
// links are out in the world, so they keep working.
func StoreSlug(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}), "-")
}

// StoreByCode finds the one store a code or an older slug names. Two stores that
// match the same one match neither, so a link never opens the wrong shop.
func StoreByCode(shops []backend.Shop, code string) (backend.Shop, bool) {
	var found backend.Shop
	matches := 0
	for _, s := range shops {
		if code != "" && (StoreCode(s.Name) == code || StoreSlug(s.Name) == code) {
			found = s
			matches++
		}
	}
	return found, matches == 1
}

// StorePath is the store's own page.
func StorePath(name string) string { return "/store/" + url.PathEscape(name) }

// StoreLink is the public link to share: short unless its code is ambiguous.
func StoreLink(shops []backend.Shop, name string) string {
	code := StoreCode(name)
	if s, ok := StoreByCode(shops, code); ok && s.Name == name {
		return ShortOrigin + "/s/" + code
	}
	return PublicOrigin + StorePath(name)
}

// PreviewImage is the 1200x630 picture chat apps show beside a link, with the
// whole photo padded rather than cropped. Empty pictures fall back to the logo.
func PreviewImage(src string) string {
	if src == "" {
		return PublicOrigin + "/static/images/logo.png"
	}
	return strings.Replace(src, "/image/upload/", "/image/upload/c_pad,b_white,w_1200,h_630,f_jpg,q_auto/", 1)
}
