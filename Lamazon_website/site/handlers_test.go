package site

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"lamazon/website/backend"
	"lamazon/website/shop"
)

// A sign-in link must never be able to send a shopper off the site.
func TestLocalPath(t *testing.T) {
	for in, want := range map[string]string{
		"":                     "/",
		"/cart":                "/cart",
		"/search?q=a":          "/search?q=a",
		"//evil.example":       "/",
		"/\\evil.example":      "/",
		"https://evil.example": "/",
		"javascript:alert(1)":  "/",
	} {
		if got := localPath(in); got != want {
			t.Errorf("localPath(%q) = %q, want %q", in, got, want)
		}
	}
}

// The basket survives a round trip through its cookie.
func TestCartCookieRoundTrip(t *testing.T) {
	rec := httptest.NewRecorder()
	shop.SaveCart(rec, []shop.CartLine{{ID: "item-1", Qty: 2}})
	req := httptest.NewRequest("GET", "/cart", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	lines := shop.ReadCart(req)
	if len(lines) != 1 || lines[0].ID != "item-1" || lines[0].Qty != 2 {
		t.Fatalf("ReadCart after SaveCart = %+v", lines)
	}
}

// A panicking handler must answer with the error screen, not a dropped connection.
func TestRecovererShowsErrorScreen(t *testing.T) {
	h := recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Something went wrong") {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestBackendDown(t *testing.T) {
	if !backendDown(&url.Error{Op: "Get", URL: "x", Err: errors.New("refused")}) {
		t.Error("unreachable API should count as down")
	}
	if backendDown(&backend.APIError{Status: 404}) || !backendDown(&backend.APIError{Status: 502}) {
		t.Error("only 5xx answers count as down")
	}
	if backendDown(errors.New("no offer from shop")) {
		t.Error("a plain error is not an outage")
	}
}

func TestFirebaseWorkerIsServedAtRootScope(t *testing.T) {
	h := New("http://127.0.0.1:1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/firebase-messaging-sw.js", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "onBackgroundMessage") {
		t.Fatalf("worker: %d %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Service-Worker-Allowed"); got != "/" {
		t.Fatalf("worker scope header = %q", got)
	}
}

// A first visit goes to sign-up, but "Browse the shop" (/?browse=1) must
// always reach the shop, or a visitor without the cookie loops forever.
func TestBrowseTheShopNeverLoops(t *testing.T) {
	h := New("http://127.0.0.1:1") // no API: the page may fail, but must not bounce
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/login") {
		t.Fatalf("first visit: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/?browse=1", nil))
	if rec.Code == http.StatusSeeOther {
		t.Fatalf("browse the shop bounced to %q", rec.Header().Get("Location"))
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), visitedCookie) {
		t.Fatal("browse the shop did not remember the visit")
	}
}

// A listing whose options are priced per combination opens on its starting
// price. It used to 404: the page asks for a price with nothing picked yet,
// and only an exact combination had one.
func TestProductPageOpensWithOptionsUnpicked(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/products/item-46" {
			w.Write([]byte(`{"id":"item-46","name":"Donner DMK25","price":6027,"mrp":14000,
				"options":[{"name":"MODEL","values":["N-25","N-32"]}],
				"variantPrices":[{"choices":[{"name":"MODEL","value":"N-25"}],"price":6027},
				                 {"choices":[{"name":"MODEL","value":"N-32"}],"price":11570}]}`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	defer api.Close()

	rec := httptest.NewRecorder()
	New(api.URL).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/p/item-46", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Donner DMK25") {
		t.Fatalf("product page: %d, body has product = %v", rec.Code, strings.Contains(rec.Body.String(), "Donner DMK25"))
	}
	if !strings.Contains(rec.Body.String(), "6,027") {
		t.Error("page did not open on the starting price")
	}
}

// A shared short link opens the shop, and its page carries the link preview.
func TestStoreShareLink(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/shops" {
			w.Write([]byte(`[{"name":"Lalit Tech.","tagline":"Electronics","imageUrl":"https://res.cloudinary.com/x/image/upload/v1/a.png"}]`))
			return
		}
		if r.URL.Path == "/api/products" {
			w.Write([]byte(`[{"id":"item-1","publicId":"abc123","name":"Burger","store":"Lalit Tech."}]`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	defer api.Close()
	h := New(api.URL)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	if rec := get("/s/lalit-tech"); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/store/Lalit%20Tech." {
		t.Fatalf("short link: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := get("/s/" + strings.ToUpper(shop.StoreCode("Lalit Tech."))); rec.Header().Get("Location") != "/store/Lalit%20Tech." {
		t.Fatalf("shop code: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := get("/s/" + shop.ProductCode(backend.Product{PublicID: "abc123"})); rec.Header().Get("Location") != "/p/abc123" {
		t.Fatalf("product code: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	for path, hidden := range map[string]bool{"/admin": true, "/delivery": true, "/staff-api/admin/items": true, "/stores": false} {
		if got := get(path).Header().Get("X-Robots-Tag") != ""; got != hidden {
			t.Errorf("%s hidden from search engines = %v, want %v", path, got, hidden)
		}
	}
	if rec := get("/s/nobody"); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown short link: %d", rec.Code)
	}
	body := get("/store/Lalit%20Tech.").Body.String()
	for _, want := range []string{`data-link="https://uniminute.in/s/` + shop.StoreCode("Lalit Tech.") + `"`, `property="og:image" content="https://res.cloudinary.com/x/image/upload/c_pad`} {
		if !strings.Contains(body, want) {
			t.Errorf("store page is missing %s", want)
		}
	}
}
