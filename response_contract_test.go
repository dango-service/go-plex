package plex

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLibraryResponseRequiresContainer(t *testing.T) {
	for _, body := range []string{"", "  ", "null", "{}", `{"MediaContainer":null}`, `{"MediaContainer":`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer srv.Close()
			c := NewClient(srv.URL, "fixture", WithHTTPClient(srv.Client()))
			if _, _, err := c.Library.GetSections(context.Background()); err == nil {
				t.Fatal("invalid library response accepted")
			}
		})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(204)
			return
		}
		fmt.Fprint(w, `{"MediaContainer":{"size":0}}`)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "fixture", WithHTTPClient(srv.Client()))
	if rows, _, err := c.Library.GetSections(context.Background()); err != nil || len(rows) != 0 {
		t.Fatalf("valid empty container rejected: %+v %v", rows, err)
	}
	if _, err := c.doRequest(context.Background(), http.MethodDelete, "/fixture", nil, nil); err != nil {
		t.Fatal(err)
	}
}
