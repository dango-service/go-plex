package plex

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWatchlistReadsAccountCloudInsteadOfPMS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/watchlist" || r.Header.Get("Accept") != "application/json" || r.Header.Get("X-Plex-Token") != "fixture" || r.Header.Get("X-Plex-Container-Start") != "1" || r.Header.Get("X-Plex-Container-Size") != "2" {
			t.Error("incorrect scoped cloud request")
		}
		for _, name := range []string{"includeGuids", "includeCollections", "includeExternalMedia"} {
			if r.URL.Query().Get(name) != "1" {
				t.Error("missing metadata query")
			}
		}
		w.Header().Set("X-Plex-Container-Total-Size", "3")
		fmt.Fprint(w, `{"MediaContainer":{"size":1,"Metadata":[{"ratingKey":"cloud-id","type":"show","title":"Native","Guid":[{"id":"tvdb://100"}]}]}}`)
	}))
	defer server.Close()
	client := NewClient("http://pms.invalid", "fixture", WithWatchlistURL(server.URL+"/watchlist"))
	page, err := client.Watchlist.Get(context.Background(), 1, 2)
	if err != nil || page.Total != 3 || page.Size != 1 || len(page.Items) != 1 || page.Items[0].RatingKey.String() != "cloud-id" {
		t.Fatal(page, err)
	}
}

func TestWatchlistRejectsBadEvidenceAndPreservesStatus(t *testing.T) {
	for _, fixture := range []struct {
		name, body, total string
		status            int
	}{
		{"envelope", `{}`, "", 200},
		{"negative", `{"MediaContainer":{"size":-1}}`, "", 200},
		{"bad_total", `{"MediaContainer":{}}`, "not-a-number", 200},
		{"unauthorized", `{"error":"do not echo"}`, "", 401},
		{"not_found", `{}`, "", 404},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if fixture.total != "" {
					w.Header().Set("X-Plex-Container-Total-Size", fixture.total)
				}
				w.WriteHeader(fixture.status)
				fmt.Fprint(w, fixture.body)
			}))
			defer srv.Close()
			client := NewClient("", "fixture", WithWatchlistURL(srv.URL))
			_, err := client.Watchlist.Get(context.Background(), 0, 1)
			if err == nil {
				t.Fatal("invalid evidence accepted")
			}
			if fixture.status != 200 {
				var status *ErrorResponse
				if !errors.As(err, &status) || status.StatusCode != fixture.status || strings.Contains(err.Error(), "do not echo") {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestWatchlistBoundsAndCancellation(t *testing.T) {
	for _, kind := range []string{"redirect", "oversize", "cancelled", "invalid_page"} {
		t.Run(kind, func(t *testing.T) {
			targetCalls := 0
			target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls++; fmt.Fprint(w, `{"MediaContainer":{}}`) }))
			defer target.Close()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if kind == "redirect" {
					http.Redirect(w, r, target.URL, 302)
					return
				}
				fmt.Fprintf(w, `{"MediaContainer":{"Metadata":[{"title":"%s"}]}}`, strings.Repeat("x", 2048))
			}))
			defer srv.Close()
			client := NewClient("", "fixture", WithWatchlistURL(srv.URL), WithMaxBodyBytes(1024))
			ctx := context.Background()
			start := 0
			if kind == "cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if kind == "invalid_page" {
				start = -1
			}
			_, err := client.Watchlist.Get(ctx, start, 1)
			if err == nil || targetCalls != 0 {
				t.Fatal("unbounded or redirected request accepted", err, targetCalls)
			}
			if kind == "cancelled" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}
