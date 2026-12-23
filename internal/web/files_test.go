package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/inryeol/blog/internal/filestore"
)

// 응답 전체 마감보다 오래 걸려도, 계속 받아가는 동안에는 잘리지 않아야 한다.
// recovering의 trackedWriter에 Unwrap이 빠지면 여기서 잡힌다.
func TestFileOutlivesTheServerWriteTimeout(t *testing.T) {
	files := filestore.New(t.TempDir())
	data := "\x1a\x45\xdf\xa3" + strings.Repeat("x", 16<<20)
	saved, err := files.Save(strings.NewReader(data), "a.webm", int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(handlerFor(t, seedTestDB(t), WithFiles(files)))
	srv.Config.WriteTimeout = 200 * time.Millisecond
	srv.Start()
	defer srv.Close()

	resp, err := http.Get(srv.URL + saved.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	time.Sleep(500 * time.Millisecond)
	n, err := io.Copy(io.Discard, resp.Body)
	if err != nil || n != int64(len(data)) {
		t.Fatalf("%d/%d바이트에서 끊겼다: %v", n, len(data), err)
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL+saved.URL, nil)
	req.Header.Set("Range", "bytes=1-3")
	part, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer part.Body.Close()
	b, _ := io.ReadAll(part.Body)
	if part.StatusCode != http.StatusPartialContent || string(b) != data[1:4] {
		t.Errorf("Range가 %d %q", part.StatusCode, b)
	}
}
