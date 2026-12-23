package web

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/inryeol/blog/internal/filestore"
)

// fileIdle은 첨부를 받는 쪽이 한 조각도 안 가져가는 채로 버틸 수 있는 시간이다.
const fileIdle = time.Minute

// WithFiles는 `/files/`로 첨부 파일을 내보낸다. 없으면 전부 404다.
func WithFiles(files *filestore.Store) Option {
	return func(o *options) { o.files = files }
}

// handleFile은 첨부 파일을 내보낸다.
//
// `/img/`와 같은 한계가 있다: 어느 글이 이 파일을 쓰는지 보지 않으므로, 숨긴
// 글의 첨부도 해시를 알면 받을 수 있다.
func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if s.files == nil {
		http.NotFound(w, r)
		return
	}
	f, kind, err := s.files.Open(name)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			fmt.Printf("첨부 열기 실패(%s): %v\n", name, err)
		}
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	h := w.Header()
	h.Set("Content-Type", kind.MIME)
	h.Set("X-Content-Type-Options", "nosniff")
	if !kind.Video {
		// 파일 이름은 안 적는다. 비워두면 브라우저가 링크의 download 속성을 쓴다.
		h.Set("Content-Disposition", "attachment")
	}
	// 이름이 내용의 해시라 바뀔 수 없다(/img/와 같다).
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	// ServeContent가 Range를 처리한다. 동영상은 이게 없으면 뒤로 건너뛸 수 없고
	// 사파리는 아예 재생하지 않는다. 수정 시각은 ETag가 대신하므로 비운다.
	h.Set("ETag", `"`+name+`"`)
	http.ServeContent(&idleWriter{ResponseWriter: w, rc: http.NewResponseController(w)}, r, name, time.Time{}, f)
}

// idleWriter는 조각을 쓸 때마다 쓰기 마감을 뒤로 민다.
//
// 서버의 WriteTimeout 60초는 응답 전체의 마감이라 큰 파일을 도중에 자른다.
// 서버 값을 늘리면 다른 공개 응답의 방어까지 헐거워지므로 이 응답만 늘린다.
type idleWriter struct {
	http.ResponseWriter
	rc *http.ResponseController
}

func (i *idleWriter) Write(p []byte) (int, error) {
	_ = i.rc.SetWriteDeadline(time.Now().Add(fileIdle))
	return i.ResponseWriter.Write(p)
}
