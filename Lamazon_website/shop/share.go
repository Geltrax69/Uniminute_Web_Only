package shop

import (
	"net/url"
	"strings"
	"unicode"

	"lamazon/website/backend"
)

// PublicOrigin is where shared links point, whichever host drew the page: a QR
// printed from a preview deployment must still open the real shop.
const PublicOrigin = "https://www.uniminute.in"

// StoreSlug is a store's name as it appears in /s/{slug}. Names end in dots and
// hold spaces, and chat apps cut a link short at either.
func StoreSlug(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}), "-")
}

// StoreBySlug finds the one store a slug names. Two stores that shorten to the
// same slug match neither, so a link never opens the wrong shop.
func StoreBySlug(shops []backend.Shop, slug string) (backend.Shop, bool) {
	var found backend.Shop
	matches := 0
	for _, s := range shops {
		if slug != "" && StoreSlug(s.Name) == slug {
			found = s
			matches++
		}
	}
	return found, matches == 1
}

// StorePath is the store's own page.
func StorePath(name string) string { return "/store/" + url.PathEscape(name) }

// StoreLink is the public link to share: short when the slug is unambiguous.
func StoreLink(shops []backend.Shop, name string) string {
	slug := StoreSlug(name)
	if s, ok := StoreBySlug(shops, slug); ok && s.Name == name {
		return PublicOrigin + "/s/" + url.PathEscape(slug)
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
