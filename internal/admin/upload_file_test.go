package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/inryeol/blog/internal/filestore"
	"github.com/inryeol/blog/internal/markdown"
	"github.com/inryeol/blog/internal/web"
)

func uploadFile(h http.Handler, name string, data []byte) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/api/admin/files?name="+url.QueryEscape(name), bytes.NewReader(data))
	r.Header.Set("Origin", "http://"+r.Host)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func fileHandlers(t *testing.T) (adm, public http.Handler, dir string) {
	t.Helper()
	sqlDB := testDB(t)
	dir = t.TempDir()
	files := filestore.New(dir)
	a, err := New(sqlDB, nil, OpenRouterConfig{}, WithFiles(files))
	if err != nil {
		t.Fatal(err)
	}
	p, err := web.New(sqlDB, web.WithFiles(files))
	if err != nil {
		t.Fatal(err)
	}
	return a.Handler(), p.Handler(), dir
}

// 올린 것이 공개 주소에서 그대로 나오고, 본문에 넣을 한 줄이 재생기·카드로
// 그려지는 데까지를 한 번에 본다. 세 패키지가 주소 모양 하나로 이어져 있다.
func TestUploadedFileIsServedAndRendered(t *testing.T) {
	adm, public, dir := fileHandlers(t)
	for _, tc := range []struct{ name, data, mime, html string }{
		{"내 [발표]_v1*.key", "PK\x03\x04keynote", "application/vnd.apple.keynote", `download="내 [발표]_v1*.key"`},
		{"deck.PPTX", "PK\x03\x04powerpoint", "application/vnd.openxmlformats-officedocument.presentationml.presentation", "PowerPoint · 내려받기"},
		{"old.ppt", "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1old", "application/vnd.ms-powerpoint", "내려받기"},
		{"IMG_1.MOV", "\x00\x00\x00\x14ftypqt  movie", "video/mp4", "<video controls"},
		{"a.webm", "\x1a\x45\xdf\xa3 webm", "video/webm", "<video controls"},
	} {
		rec := uploadFile(adm, tc.name, []byte(tc.data))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
		var got fileResp
		decode(t, rec, &got)

		out := httptest.NewRecorder()
		public.ServeHTTP(out, httptest.NewRequest(http.MethodGet, got.URL, nil))
		if out.Code != http.StatusOK || out.Body.String() != tc.data {
			t.Errorf("%s: 공개 주소가 %d %q", tc.name, out.Code, out.Body)
		}
		if ct := out.Header().Get("Content-Type"); ct != tc.mime {
			t.Errorf("%s: Content-Type %q", tc.name, ct)
		}
		video := strings.HasPrefix(tc.mime, "video/")
		if attached := out.Header().Get("Content-Disposition") == "attachment"; attached == video {
			t.Errorf("%s: 내려받기 여부가 %v", tc.name, attached)
		}

		html, err := markdown.New().Render("앞\n\n" + got.Markdown + "\n\n뒤")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(html), tc.html) {
			t.Errorf("%s: %q가 없다:\n%s", tc.name, tc.html, html)
		}

		rec = uploadFile(adm, "다른이름"+tc.name, []byte(tc.data))
		decode(t, rec, &got)
		if !got.Existed {
			t.Errorf("%s: 같은 내용을 다시 올렸는데 existed가 아니다", tc.name)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Errorf("파일이 %d개다. 임시 파일이 남거나 중복 저장됐다: %v", len(entries), entries)
	}
}

func TestUploadFileRefusals(t *testing.T) {
	adm, public, dir := fileHandlers(t)
	for _, tc := range []struct {
		name, data string
		want       int
	}{
		{"x.html", "<script>alert(1)</script>", http.StatusUnsupportedMediaType},
		{"x.mp4", "<script>alert(1)</script>", http.StatusUnsupportedMediaType},
		{"id.key", "-----BEGIN PRIVATE KEY-----", http.StatusUnsupportedMediaType},
		{"x.key", "", http.StatusBadRequest},
		{"", "PK\x03\x04", http.StatusUnsupportedMediaType},
	} {
		if rec := uploadFile(adm, tc.name, []byte(tc.data)); rec.Code != tc.want {
			t.Errorf("%q: %d, %d여야 한다", tc.name, rec.Code, tc.want)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/api/admin/files?name=x.mp4", strings.NewReader("x"))
	r.Header.Set("Origin", "http://"+r.Host)
	r.ContentLength = filestore.MaxBytes + 1
	rec := httptest.NewRecorder()
	adm.ServeHTTP(rec, r)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("너무 큰 파일이 %d다", rec.Code)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("거절한 것이 남았다: %v", entries)
	}
	for _, path := range []string{"/files/" + strings.Repeat("a", 64) + ".key", "/files/..%2Fblog.db", "/files/blog.db"} {
		out := httptest.NewRecorder()
		public.ServeHTTP(out, httptest.NewRequest(http.MethodGet, path, nil))
		if out.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, out.Code)
		}
	}
}

// 문장 안의 첨부 링크는 글자로 남는다.
func TestInlineFileLinkStaysALink(t *testing.T) {
	html, err := markdown.New().Render("자료는 [여기](/files/" + strings.Repeat("a", 64) + ".key)다.")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(html), "extcard") {
		t.Errorf("문장이 카드가 됐다: %s", html)
	}
}
