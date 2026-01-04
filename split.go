package main

import (
	"iter"
	"strings"
)

func SplitByPage(size int) func(text string) iter.Seq2[int, string] {
	return func(text string) iter.Seq2[int, string] {
		return func(yield func(int, string) bool) {
			lines := strings.Split(text, "\n")
			var buffer strings.Builder
			pageNum := 0

			for _, line := range lines {
				// Check if adding this line (plus newline if buffer not empty) would exceed size
				lineWithNewline := line
				if buffer.Len() > 0 {
					lineWithNewline = "\n" + line
				}

				// If adding this line would exceed the size and we have content, yield current buffer
				if buffer.Len() > 0 && buffer.Len()+len(lineWithNewline) > size {
					if !yield(pageNum, buffer.String()) {
						return
					}
					pageNum++
					buffer.Reset()
					buffer.WriteString(line)
				} else {
					// Add line to buffer
					if buffer.Len() > 0 {
						buffer.WriteString("\n")
					}
					buffer.WriteString(line)
				}
			}

			// Yield any remaining content
			if buffer.Len() > 0 {
				yield(pageNum, buffer.String())
			}
		}
	}
}
