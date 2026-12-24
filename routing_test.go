package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHealthRoute(t *testing.T) {
	router := newRouter(apiConfig{})
	for path, want := range map[string]int{
		"/v1/health": http.StatusOK,
		"/health":    http.StatusNotFound,
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("GET %s returned %d, want %d", path, rec.Code, want)
		}
	}
}

func TestRouteParameters(t *testing.T) {
	router := newRouter(apiConfig{})
	for _, tc := range []struct{ method, path, key, want string }{
		{"GET", "/v1/books/genre/fantasy", "genre", "fantasy"},
		{"GET", "/v1/books/rating/4", "rating", "4"},
		{"GET", "/v1/rating/123", "bookID", "123"},
		{"GET", "/v1/comments/456", "bookID", "456"},
		{"DELETE", "/v1/wishlist_books/789", "wishlistBookID", "789"},
	} {
		// Match production routes without invoking database-backed handlers.
		ctx := chi.NewRouteContext()
		if !router.Match(ctx, tc.method, tc.path) {
			t.Errorf("no route for %s %s", tc.method, tc.path)
			continue
		}
		req := httptest.NewRequestWithContext(context.WithValue(t.Context(), chi.RouteCtxKey, ctx), tc.method, tc.path, nil)
		if got := chi.URLParam(req, tc.key); got != tc.want {
			t.Errorf("%s parameter %s = %q, want %q", tc.path, tc.key, got, tc.want)
		}
	}
}
