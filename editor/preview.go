package editor

import (
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/reader"
	"ofam.dev/o-tui/screen"
)

// previewLens renders formatted Markdown using reader.DefaultLayout or a host PreviewFunc.
type previewLens struct {
	file   *file
	top    int
	render PreviewFunc
}

func (t *previewLens) view() View                    { return ViewPreview }
func (t *previewLens) open(int) string               { return "" }
func (t *previewLens) place() int                    { return t.file.editor().Offset(t.file.editor().Cursor()) }
func (t *previewLens) setRenderer(fn PreviewFunc)    { t.render = fn }
func (t *previewLens) settle(Filter)                 {}
func (t *previewLens) size(int, int, int, bool)      {}
func (t *previewLens) command(cmdArg) []Event        { return nil }
func (t *previewLens) answer(string, string) []Event { return nil }
func (t *previewLens) choose(row int)                { t.top = max(0, row) }
func (t *previewLens) column(int)                    {}
func (t *previewLens) click(clickTarget)             {}
func (t *previewLens) wheel(delta int)               { t.choose(t.top + delta*3) }
func (t *previewLens) where() string                 { return t.file.at() }
func (t *previewLens) hint() string                  { return "j/k scroll · tab text" }

func (t *previewLens) facts(out *Facts) {
	out.Cursor = host.Cursor{At: t.top, Size: 4*t.file.editor().Lines() + 1, Chrome: chrome, RowHeight: 1}
}

func (t *previewLens) draw(scr *screen.Screen, pal screen.Palette, _ bool, r screen.Rect, _ string) {
	w := max(10, min(r.W-4, 110))
	var content reader.Content
	if t.render != nil {
		content = t.render(t.file.text(), w, pal)
	}
	if content == nil {
		content = reader.DefaultLayout(reader.Document{Path: t.file.at(), Format: "markdown", Text: t.file.text()}, w, false)
	}
	total := content.Len()
	top := min(t.top, max(0, total-r.H))
	for i := top; i < total && i-top < r.H; i++ {
		content.Draw(scr, i, r.X+2, r.Y+i-top, r.W-4, pal.Text, pal.Bg, pal)
	}
	scr.DrawScrollBadge(r.X+r.W, r.Y-1, top, min(r.H, total-top), total, pal, pal.Bg)
}
