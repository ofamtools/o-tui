package editor

import (
	"fmt"

	"ofam.dev/o-tui/grid"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/screen"
)

// lens shows a file in one presentation and edits it in place through the shared text buffer.
type lens interface {
	view() View
	open(at int) string
	place() int
	settle(filter Filter)
	size(w, h, scrolloff int, pastEnd bool)
	command(c cmdArg) []Event
	answer(name, text string) []Event
	choose(row int)
	column(step int)
	click(in clickTarget)
	wheel(delta int)
	facts(out *Facts)
	where() string
	hint() string
	draw(scr *screen.Screen, pal screen.Palette, live bool, r screen.Rect, search string)
}

const answerPrefix = "answer:"

func ask(f *file, name, title, initial string) []Event {
	return []Event{Prompt{Title: title, Body: f.name(), Initial: initial, Arg: answerPrefix + name}}
}

func status(format string, args ...any) []Event {
	return []Event{Status{Text: fmt.Sprintf(format, args...)}}
}

func problem(text string) []Event { return []Event{Status{Text: text, IsErr: true}} }

func done(out []Event, format string, args ...any) []Event {
	if out != nil {
		return out
	}
	return status(format, args...)
}

func short(text string) string { return screen.Truncate(grid.OneLine(text), 80) }

func cursorOf(at, n, top, bottom, lines int) host.Cursor {
	return host.Cursor{At: at, Size: n, Chrome: lines, RowHeight: 1, ViewTop: top, ViewBottom: bottom, HasViewport: true}
}
