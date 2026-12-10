package simples3

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// shortReader returns at most max bytes per Read, like an *os.File does for
// reads over 1 GiB on Linux.
type shortReader struct {
	*bytes.Reader
	max int
}

func (r *shortReader) Read(p []byte) (int, error) {
	if len(p) > r.max {
		p = p[:r.max]
	}
	return r.Reader.Read(p)
}

func TestFilePut_ContentSHA256WithShortReads(t *testing.T) {
	data := bytes.Repeat([]byte("simples3"), 4096)
	want := fmt.Sprintf("%x", sha256.Sum256(data))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(body)); got != want {
			t.Errorf("body hash = %s, want %s", got, want)
		}
		if got := r.Header.Get("x-amz-content-sha256"); got != want {
			t.Errorf("x-amz-content-sha256 = %s, want %s", got, want)
		}
		w.Header().Set("ETag", `"etag"`)
	}))
	defer server.Close()

	s := New("us-east-1", "access", "secret").SetEndpoint(server.URL)
	_, err := s.FilePut(UploadInput{
		Bucket:    "bucket",
		ObjectKey: "key",
		Body:      &shortReader{Reader: bytes.NewReader(data), max: 1000},
	})
	if err != nil {
		t.Fatal(err)
	}
}
