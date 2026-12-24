package admin

import (
	"net/http"
	"testing"
)

func TestPublicInlineBlocksRouteIsGone(t *testing.T) {
	h := testHandler(t)
	rec := do(t, h, http.MethodPost, "/api/admin/blocks", `{"markdown":"본문"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("폐기한 블록 분할 API가 응답한다: HTTP %d", rec.Code)
	}
}
