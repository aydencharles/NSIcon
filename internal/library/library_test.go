package library

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nsicon/internal/catalog"
)

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func response(status int, b []byte) *http.Response {
	return &http.Response{StatusCode: status, Status: fmt.Sprint(status), Body: io.NopCloser(bytes.NewReader(b))}
}
func entry(id string) catalog.Entry {
	return catalog.Entry{ID: id, Region: "HK.zh", IconURL: "https://img-eshop.cdn.nintendo.net/i/" + strings.Repeat("a", 64) + ".jpg"}
}

func TestSyncRollback(t *testing.T) {
	l := New(t.TempDir())
	ctx := context.Background()
	good := fmt.Sprintf(`{"key":{"id":"01007EF00011E000","iconUrl":"%s"}}`, entry("").IconURL)
	l.client.Transport = transport(func(r *http.Request) *http.Response {
		if strings.HasSuffix(r.URL.Path, "US.en.json") {
			return response(200, []byte("{"))
		}
		return response(200, []byte(good))
	})
	if _, err := l.Sync(ctx, "HK.zh", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Sync(ctx, "CN.zh,US.en", "", nil); err == nil {
		t.Fatal("bad region accepted")
	}
	c, err := l.Load()
	if err != nil || len(c.Entries) != 1 || c.Entries[0].Region != "HK.zh" {
		t.Fatalf("lost existing index %v %v", c, err)
	}
}

func TestSaveOriginalAndRecover(t *testing.T) {
	l := New(t.TempDir())
	e := entry("01007EF00011E000")
	ctx := context.Background()
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	original := append(encoded.Bytes(), []byte("preserve trailing bytes")...)
	calls := 0
	body := original
	l.client.Transport = transport(func(r *http.Request) *http.Response {
		calls++
		if r.URL.String() != e.IconURL {
			t.Fatal(r.URL)
		}
		return response(200, body)
	})
	for _, skip := range []bool{false, true} {
		if got, err := l.Save(ctx, e, false); err != nil || got != skip {
			t.Fatalf("%t %v", got, err)
		}
	}
	if calls != 1 {
		t.Fatal("existing image fetched again")
	}
	body = []byte("not an image")
	if _, err := l.Save(ctx, e, true); err == nil {
		t.Fatal("invalid image accepted")
	}
	got, err := os.ReadFile(l.Path(e))
	if err != nil || !bytes.Equal(got, original) {
		t.Fatal("original bytes changed")
	}
	if err := os.WriteFile(l.Path(e), body, 0600); err != nil {
		t.Fatal(err)
	}
	body = original
	if skip, err := l.Save(ctx, e, false); err != nil || skip {
		t.Fatal("failed to repair", err)
	}
	if matches, _ := filepath.Glob(filepath.Join(filepath.Dir(l.Path(e)), ".nsicon-*")); len(matches) != 0 {
		t.Fatal(matches)
	}
}

func TestBatchPartialFailureAndCancel(t *testing.T) {
	l := New(t.TempDir())
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	l.client.Transport = transport(func(*http.Request) *http.Response { return response(200, b.Bytes()) })
	entries := []catalog.Entry{entry("01007EF00011E000"), entry("invalid"), entry("0100000000010000")}
	s, err := l.Download(context.Background(), entries, 3, false, nil)
	if err == nil || s.Failed != 1 || s.Saved != 2 {
		t.Fatalf("%+v %v", s, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := l.Download(ctx, entries, 2, false, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRetry(t *testing.T) {
	l := New(t.TempDir())
	calls := 0
	l.client.Transport = transport(func(*http.Request) *http.Response {
		calls++
		if calls == 1 {
			return response(503, nil)
		}
		return response(200, nil)
	})
	if err := l.get(context.Background(), entry("").IconURL, 5*time.Second, func(io.Reader) error { return nil }); err != nil || calls != 2 {
		t.Fatalf("%v calls=%d", err, calls)
	}
}
