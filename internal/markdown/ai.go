package markdown

import (
	"errors"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var aiContentError = parser.NewContextKey()
var aiParser = newAIParser()

// 공개 화면과 같은 문법을 쓴다. 링크가 카드로 바뀌기 전에 링크 안쪽도 검사한다.
// 검사 결과는 한 번의 파싱에만 속한다. 일반 렌더러와 저장에는 적용하지 않는다.
func newAIParser() parser.Parser {
	p := New().md.Parser()
	p.AddOptions(parser.WithASTTransformers(util.Prioritized(aiContentCheck{}, 0)))
	return p
}

// ValidateAIContent는 모델이 돌려준 마크다운의 HTML과 위험한 URL을 거른다.
// 프롬프트의 지시 준수나 본문 전반의 안전성을 보장하지 않는다.
func ValidateAIContent(body string) error {
	ctx := newParseContext()
	aiParser.Parse(text.NewReader([]byte(body)), parser.WithContext(ctx))
	err, _ := ctx.Get(aiContentError).(error)
	return err
}

type aiContentCheck struct{}

func (aiContentCheck) Transform(doc *ast.Document, reader text.Reader, ctx parser.Context) {
	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		// 링크와 이미지는 Goldmark 렌더러처럼 이스케이프와 문자 참조를 먼저 푼다.
		var dest []byte
		switch n := node.(type) {
		case *ast.RawHTML, *ast.HTMLBlock:
			return ast.WalkStop, errors.New("AI 본문에 HTML이 포함되어 있다")
		case *ast.Link:
			dest = util.URLEscape(n.Destination, true)
		case *ast.Image:
			dest = util.URLEscape(n.Destination, true)
		case *ast.AutoLink:
			dest = util.URLEscape(n.URL(reader.Source()), false)
		default:
			return ast.WalkContinue, nil
		}
		if html.IsDangerousURL(dest) {
			return ast.WalkStop, errors.New("AI 본문에 허용하지 않는 링크가 있다")
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		ctx.Set(aiContentError, err)
	}
}
