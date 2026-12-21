package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Box struct {
	width   int
	builder strings.Builder
}

func NewBox(width int) *Box {
	if width < 2 {
		width = DefaultCardWidth
	}
	return &Box{
		width: width,
	}
}

func (b *Box) AddLine(text string) {
	var content string
	contentWidth := b.width - 2
	if utf8.RuneCountInString(text) <= contentWidth {
		content = RenderContentLine(text, b.width)
		b.builder.WriteString(content)
		b.builder.WriteByte('\n')
	} else {
		strs := wrapText(text, contentWidth)
		for _, s := range strs {
			content = RenderContentLine(s, b.width)
			b.builder.WriteString(content)
			b.builder.WriteByte('\n')
		}
	}
}

func (b *Box) AddField() {

}

func (b *Box) AddSeparator() {
	content := RenderHorizontalLine(b.width, HorizontalSepLeftLine, HorizontalSepRightLine)
	b.builder.WriteString(content)
	b.builder.WriteByte('\n')
}

func (b *Box) String() string {
	top := RenderHorizontalLine(b.width, HorizontalTopLeftLine, HorizontalTopRightLine)
	content := b.builder.String()
	bottom := RenderHorizontalLine(b.width, HorizontalBotLeftLine, HorizontalBotRightLine)
	return fmt.Sprintf("%s\n%s%s", top, content, bottom)
}
