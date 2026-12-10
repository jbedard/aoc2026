package lib

import (
	"iter"
	"strings"
)

func ReadChunks(content string) iter.Seq[string] {
	return strings.SplitSeq(strings.Trim(content, "\n"), " ")
}

func ReadLines(content string) iter.Seq[string] {
	return strings.Lines(strings.Trim(content, "\n"))
}

func ReadChars(content string) iter.Seq[string] {
	return strings.SplitSeq(strings.Trim(content, "\n"), "")
}
