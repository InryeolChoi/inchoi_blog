package admin

import (
	"errors"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/inryeol/blog/internal/filestore"
)

// fileIdle은 첨부 업로드가 한 바이트도 안 오는 채로 버틸 수 있는 시간이다.
//
// 전체 시간을 정하지 않는다. 수백 MB가 몇 분 걸릴지는 회선이 정하는 것이라,
// 어떤 값을 골라도 느린 집에서는 끊기고 빠른 집에서는 의미가 없다.
const fileIdle = time.Minute

// fileNameMax는 본문에 적을 파일 이름의 최대 글자 수다.
const fileNameMax = 120

type fileResp struct {
	URL     string `json:"url"`
	Bytes   int64  `json:"bytes"`
	Existed bool   `json:"existed"`
	// Markdown은 본문에 그대로 넣을 한 줄이다. 이미지와 같은 이유로 서버가 만든다.
	Markdown string `json:"markdown"`
}

// Option은 admin 서버에 더하는 선택지다.
type Option func(*Server)

// WithFiles는 첨부 파일(동영상·발표 자료) 업로드를 연다. 없으면 503이다.
func WithFiles(files *filestore.Store) Option {
	return func(s *Server) { s.files = files }
}

// handleUploadFile은 `?name=파일이름`과 본문 그대로의 바이트를 받는다.
//
// multipart가 아닌 이유는 파일 하나뿐이라 감쌀 것이 없고, ParseMultipartForm이
// 큰 파일을 임시 폴더에 한 번 더 쓰기 때문이다.
func (s *Server) handleUploadFile(w http.ResponseWriter, r *http.Request) {
	if s.files == nil {
		writeErr(w, http.StatusServiceUnavailable, "첨부 파일 저장소가 설정되지 않았다")
		return
	}
	// 크기를 모르면 자리가 있는지 미리 잴 수 없다. 브라우저는 언제나 보낸다.
	if r.ContentLength < 0 {
		writeErr(w, http.StatusLengthRequired, "파일 크기를 알 수 없다")
		return
	}
	if r.ContentLength > filestore.MaxBytes {
		writeErr(w, http.StatusRequestEntityTooLarge, "파일이 너무 크다 (512MB까지)")
		return
	}

	name := r.URL.Query().Get("name")
	rc := http.NewResponseController(w)
	body := &idleReader{r: http.MaxBytesReader(w, r.Body, filestore.MaxBytes), rc: rc}
	saved, err := s.files.Save(body, name, r.ContentLength)
	// 서버의 쓰기 마감(60초)은 요청을 읽기 시작할 때 이미 걸렸다. 오래 걸린
	// 업로드는 다 저장하고도 응답을 못 보내므로 여기서 다시 잡는다.
	_ = rc.SetWriteDeadline(time.Now().Add(fileIdle))
	if err != nil {
		switch {
		case errors.Is(err, filestore.ErrType), errors.Is(err, filestore.ErrContent):
			writeErr(w, http.StatusUnsupportedMediaType, err.Error())
		case errors.Is(err, filestore.ErrEmpty):
			writeErr(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, filestore.ErrSpace):
			writeErr(w, http.StatusInsufficientStorage, err.Error())
		default:
			log.Printf("admin 첨부 저장 실패: %v", err)
			writeErr(w, http.StatusInternalServerError, "파일을 저장하지 못했다")
		}
		return
	}
	log.Printf("admin 첨부 %s: %q %d바이트 %s",
		map[bool]string{true: "이미 있음", false: "저장"}[saved.Existed], name, saved.Bytes, saved.URL)
	writeJSON(w, http.StatusOK, fileResp{
		URL: saved.URL, Bytes: saved.Bytes, Existed: saved.Existed,
		Markdown: "[" + linkText(name) + "](" + saved.URL + ")",
	})
}

// linkText는 파일 이름을 마크다운 링크 글자로 쓸 수 있게 만든다.
//
// `<`·`>`는 이스케이프해도 편집기가 HTML로 보고 원문 블록으로 돌리므로 뺀다.
func linkText(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '<' || r == '>' {
			return -1
		}
		return r
	}, name)
	if runes := []rune(name); len(runes) > fileNameMax {
		ext := []rune(filepath.Ext(name))
		name = string(runes[:fileNameMax-len(ext)-1]) + "…" + string(ext)
	}
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		if strings.ContainsRune("\\[]*_`~$&!", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// idleReader는 읽을 때마다 읽기 마감을 뒤로 민다. 흐르는 업로드는 안 끊기고
// 멈춘 연결만 끊긴다.
type idleReader struct {
	r  io.Reader
	rc *http.ResponseController
}

func (i *idleReader) Read(p []byte) (int, error) {
	// 지원하지 않는 ResponseWriter면 서버 기본값으로 도는 것뿐이다.
	_ = i.rc.SetReadDeadline(time.Now().Add(fileIdle))
	return i.r.Read(p)
}
