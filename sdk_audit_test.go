package plex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditSDKPlexEmpty200MustNotCertifyEmptyLibrary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer srv.Close()
	c := NewClient(srv.URL, "fixture", WithHTTPClient(srv.Client()))
	rows, _, err := c.Library.GetSections(context.Background())
	if err == nil {
		t.Fatalf("empty HTTP 200 accepted as successful library enumeration: rows=%d", len(rows))
	}
}
