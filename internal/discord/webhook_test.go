package discord

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMaskWebhookURL(t *testing.T) {
	got := MaskWebhookURL("https://discord.com/api/webhooks/123456789/abcdefghijklmnop")
	want := "https://discord.com/api/webhooks/123456789/***"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSendForwardsJSON(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(buf)
		gotBody = string(buf)
		if r.URL.Query().Get("wait") != "true" {
			t.Fatalf("wait query missing")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient()
	c.http.Transport = roundTripToLocal(srv)
	webhook := "https://discord.com/api/webhooks/99/testtoken"

	_, err := c.Send(context.Background(), webhook, []byte(`{"embeds":[{"title":"t"}]}`), SendOptions{Wait: true})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody != `{"embeds":[{"title":"t"}]}` {
		t.Fatalf("body=%q", gotBody)
	}
}

func roundTripToLocal(srv *httptest.Server) http.RoundTripper {
	return roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		req.URL.Scheme = "http"
		req.URL.Host = srv.Listener.Addr().String()
		return http.DefaultTransport.RoundTrip(req)
	})
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}