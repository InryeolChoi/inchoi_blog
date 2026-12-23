package markdown

import (
	"html/template"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/inryeol/blog/internal/filestore"
)

// 제 문단을 통째로 차지한 첨부 링크(`[발표.key](/files/…)`)를 그린다.
// 동영상은 재생기로, 발표 자료는 내려받는 카드로 나간다. 본문은 평범한 링크라
// 문장 안에 있으면 글자 링크로 남고, 다른 마크다운 도구에서도 깨지지 않는다.

var kindAttachment = gast.NewNodeKind("Attachment")

type attachmentNode struct {
	gast.BaseBlock
	URL  string
	Name string
	File filestore.Kind
}

func (n *attachmentNode) Kind() gast.NodeKind { return kindAttachment }

func (n *attachmentNode) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, map[string]string{"URL": n.URL, "Name": n.Name}, nil)
}

type attachmentTransformer struct{}

func (t *attachmentTransformer) Transform(doc *gast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	// 걷는 도중에 트리를 고치면 순회가 흔들린다. 먼저 모으고 나중에 바꾼다.
	found := map[*gast.Paragraph]*attachmentNode{}
	_ = gast.Walk(doc, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		p, ok := n.(*gast.Paragraph)
		if !entering || !ok {
			return gast.WalkContinue, nil
		}
		if link, ok := p.FirstChild().(*gast.Link); ok && p.ChildCount() == 1 {
			url := string(link.Destination)
			if kind, ok := filestore.KindOfURL(url); ok {
				name := string(util.UnescapePunctuations([]byte(linkLabel(link, source))))
				if name == "" {
					name = kind.Label
				}
				found[p] = &attachmentNode{URL: url, Name: name, File: kind}
			}
		}
		return gast.WalkSkipChildren, nil
	})
	for p, n := range found {
		p.Parent().ReplaceChild(p.Parent(), p, n)
	}
}

// 재생기 안의 링크는 <video>를 모르는 브라우저에만 보인다. 이름 줄의 링크는
// 언제나 보이므로, 코덱을 몰라 못 트는 사람도 받아서 볼 수 있다.
var attachmentHTML = template.Must(template.New("attachment").Parse(
	`{{if .File.Video}}<figure class="filevideo"><video controls playsinline preload="metadata" src="{{.URL}}" aria-label="{{.Name}}"></video>` +
		`<figcaption><a href="{{.URL}}" download="{{.Name}}">{{.Name}}</a></figcaption></figure>` +
		`{{else}}<a class="extcard filecard" href="{{.URL}}" download="{{.Name}}">` +
		`<span class="extcard-ico" aria-hidden="true"><svg viewBox="0 0 16 16" focusable="false">` +
		`<path d="M8 2.5v7.5M4.8 7 8 10.2 11.2 7M3 13.5h10" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg></span>` +
		`<span class="extcard-txt"><span class="extcard-t">{{.Name}}</span><span class="extcard-h">{{.File.Label}} · 내려받기</span></span></a>{{end}}` + "\n"))

type attachmentRenderer struct{}

func (r *attachmentRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindAttachment, func(w util.BufWriter, _ []byte, node gast.Node, entering bool) (gast.WalkStatus, error) {
		if !entering {
			return gast.WalkContinue, nil
		}
		if err := attachmentHTML.Execute(w, node); err != nil {
			return gast.WalkStop, err
		}
		return gast.WalkContinue, nil
	})
}

type attachmentExtension struct{}

func (e *attachmentExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(&attachmentTransformer{}, 100)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(&attachmentRenderer{}, 100)))
}
