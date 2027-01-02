package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolveDollarPreference_QuerySetsCookieAndFallback(t *testing.T) {
	// Default sin query ni cookie -> mep
	reqDefault := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	if got := resolveDollarPreference(nil, reqDefault); got != "mep" {
		t.Fatalf("default = %q; want mep", got)
	}

	// Query param ?dolar=ccl guarda cookie y devuelve ccl
	rec := httptest.NewRecorder()
	reqQuery := httptest.NewRequest(http.MethodGet, "/dashboard?dolar=ccl", nil)
	if got := resolveDollarPreference(rec, reqQuery); got != "ccl" {
		t.Fatalf("query = %q; want ccl", got)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != dollarPrefCookieName || cookies[0].Value != "ccl" {
		t.Fatalf("unexpected cookies: %+v", cookies)
	}

	// Cookie existente se respeta si no hay query param
	reqCookie := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	reqCookie.AddCookie(&http.Cookie{Name: dollarPrefCookieName, Value: "blue"})
	if got := resolveDollarPreference(nil, reqCookie); got != "blue" {
		t.Fatalf("cookie = %q; want blue", got)
	}
}
