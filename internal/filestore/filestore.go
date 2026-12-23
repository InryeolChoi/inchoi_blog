// Package filestore는 글에 붙이는 큰 파일(동영상·발표 자료)을 디스크에 둔다.
//
// # 왜 이미지처럼 DB에 안 넣나
//
// 이미지는 몇 MB라 BLOB으로 통째로 읽고 써도 된다. 동영상은 수백 MB라 그렇게
// 하면 메모리 512MB로 묶인 서비스가 죽고, 매일 뜨는 DB 백업 7벌이 전부 그만큼
// 커진다. 파일로 두면 흘려 쓰고 흘려 읽을 수 있고, 동영상을 끝까지 안 받고
// 건너뛰는 Range 요청도 표준 라이브러리가 처리한다.
//
// # 이름이 곧 정보의 전부다
//
// 저장 이름은 `{내용의 sha256}.{확장자}`이고 주소도 `/files/` 뒤에 그대로 쓴다.
// 별도의 표가 없으므로 DB를 갈아끼워도 파일과 어긋날 것이 없다. 사람이 지은
// 파일 이름은 본문의 링크 글자에만 있다.
package filestore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

// MaxBytes는 파일 하나의 최대 크기다. internal/admin/static/admin.js의
// fileMaxBytes와 같아야 한다.
const MaxBytes = 512 << 20

// reserveBytes는 디스크에 언제나 남겨둘 양이다. DB와 백업이 같은 디스크를 쓰므로
// 첨부가 디스크를 채우면 글 저장까지 멈춘다.
const reserveBytes = 2 << 30

const urlPrefix = "/files/"

var (
	ErrType    = errors.New("받지 않는 형식이다. key·pptx·ppt·mp4·m4v·mov·webm만 된다")
	ErrContent = errors.New("파일 내용이 확장자와 다르다")
	ErrEmpty   = errors.New("빈 파일이다")
	ErrSpace   = errors.New("서버 디스크에 남은 자리가 모자란다")
)

// Kind는 받는 형식 하나다.
type Kind struct {
	Label string
	MIME  string
	// Video면 글 안에서 재생하고, 아니면 내려받는 카드로 그린다.
	Video bool
	match func(head []byte) bool
}

func isZip(b []byte) bool  { return bytes.HasPrefix(b, []byte("PK\x03\x04")) }
func isOLE(b []byte) bool  { return bytes.HasPrefix(b, []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")) }
func isEBML(b []byte) bool { return bytes.HasPrefix(b, []byte("\x1a\x45\xdf\xa3")) }

// isMP4는 MP4와 QuickTime이 같이 쓰는 상자 구조인지 본다. 오래된 MOV는 ftyp
// 없이 다른 상자로 시작한다.
func isMP4(b []byte) bool {
	if len(b) < 8 {
		return false
	}
	switch string(b[4:8]) {
	case "ftyp", "moov", "mdat", "wide", "free", "skip":
		return true
	}
	return false
}

// kinds의 MIME은 응답 헤더로 그대로 나간다. **브라우저가 문서로 여는 형식을
// 넣지 않는다** — 우리 도메인에서 남의 스크립트가 돌게 된다(SVG와 같은 이유).
//
// mov를 video/mp4로 내보내는 것은 의도한 것이다. 상자 구조가 같아서 안의 코덱을
// 아는 브라우저는 틀 수 있는데, video/quicktime이라고 적으면 이름만 보고
// 거절하는 브라우저가 있다.
var kinds = map[string]Kind{
	"key":  {Label: "Keynote", MIME: "application/vnd.apple.keynote", match: isZip},
	"pptx": {Label: "PowerPoint", MIME: "application/vnd.openxmlformats-officedocument.presentationml.presentation", match: isZip},
	"ppt":  {Label: "PowerPoint", MIME: "application/vnd.ms-powerpoint", match: isOLE},
	"mp4":  {Label: "동영상", MIME: "video/mp4", Video: true, match: isMP4},
	"m4v":  {Label: "동영상", MIME: "video/mp4", Video: true, match: isMP4},
	"mov":  {Label: "동영상", MIME: "video/mp4", Video: true, match: isMP4},
	"webm": {Label: "동영상", MIME: "video/webm", Video: true, match: isEBML},
}

var namePattern = regexp.MustCompile(`^[0-9a-f]{64}\.([a-z0-9]+)$`)

// KindOf는 저장 이름(`{sha256}.{확장자}`)의 형식을 준다. 모양이 다르면 false다.
// 경로 조각이 디스크 이름으로 쓰이기 전에 반드시 거치는 자리다.
func KindOf(name string) (Kind, bool) {
	m := namePattern.FindStringSubmatch(name)
	if m == nil {
		return Kind{}, false
	}
	k, ok := kinds[m[1]]
	return k, ok
}

// KindOfURL은 본문 링크가 우리 첨부 파일이면 그 형식을 준다.
func KindOfURL(dest string) (Kind, bool) {
	name, ok := strings.CutPrefix(dest, urlPrefix)
	if !ok {
		return Kind{}, false
	}
	return KindOf(name)
}

// Store는 첨부 파일이 놓이는 디렉터리 하나다.
type Store struct{ dir string }

// New는 dir을 쓰는 저장소를 만든다. 디렉터리는 처음 저장할 때 만든다.
func New(dir string) *Store { return &Store{dir: dir} }

// Saved는 저장 결과다.
type Saved struct {
	URL     string
	Kind    Kind
	Bytes   int64
	Existed bool
}

// Save는 r을 끝까지 흘려 저장한다. size는 미리 아는 크기이고 자리를 재는 데 쓴다.
//
// 임시 파일에 다 쓴 뒤에 이름을 바꾼다. 도중에 끊긴 업로드가 진짜 이름으로
// 남으면 같은 파일을 다시 올려도 "이미 있다"가 되어 영영 깨진 채로 남는다.
func (s *Store) Save(r io.Reader, filename string, size int64) (Saved, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	kind, ok := kinds[ext]
	if !ok {
		return Saved{}, ErrType
	}

	head := make([]byte, 8)
	n, err := io.ReadFull(r, head)
	switch {
	case err == io.EOF:
		return Saved{}, ErrEmpty
	case err != nil && err != io.ErrUnexpectedEOF:
		return Saved{}, err
	}
	head = head[:n]
	if !kind.match(head) {
		return Saved{}, ErrContent
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return Saved{}, err
	}
	free, err := freeBytes(s.dir)
	if err != nil {
		return Saved{}, err
	}
	if free-size < reserveBytes {
		return Saved{}, ErrSpace
	}

	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return Saved{}, err
	}
	// 이름을 바꾼 뒤에는 지울 것이 없어서 조용히 실패한다.
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hash), io.MultiReader(bytes.NewReader(head), r))
	if err != nil {
		return Saved{}, err
	}
	name := hex.EncodeToString(hash.Sum(nil)) + "." + ext
	saved := Saved{URL: urlPrefix + name, Kind: kind, Bytes: written}

	path := filepath.Join(s.dir, name)
	if _, err := os.Stat(path); err == nil {
		saved.Existed = true
		return saved, nil
	}
	// 백업을 내려받는 계정(deploy/fetch-files.sh)도 읽을 수 있어야 한다.
	// 어차피 공개 주소로 나가는 파일이다.
	if err := tmp.Chmod(0o644); err != nil {
		return Saved{}, err
	}
	if err := tmp.Sync(); err != nil {
		return Saved{}, err
	}
	if err := tmp.Close(); err != nil {
		return Saved{}, err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return Saved{}, err
	}
	return saved, nil
}

// Open은 저장 이름으로 파일을 연다. 이름이 이상하거나 없으면 fs.ErrNotExist다.
func (s *Store) Open(name string) (*os.File, Kind, error) {
	kind, ok := KindOf(name)
	if !ok {
		return nil, Kind{}, os.ErrNotExist
	}
	f, err := os.Open(filepath.Join(s.dir, name))
	return f, kind, err
}

func freeBytes(dir string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, fmt.Errorf("디스크 여유 확인(%s): %w", dir, err)
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}
