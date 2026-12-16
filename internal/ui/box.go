package ui

import (
	"fmt"
	"strings"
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
	content := RenderContentLine(text, b.width)
	b.builder.WriteString(content)
	b.builder.WriteByte('\n')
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
