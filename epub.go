package main

import (
	"io"
	"iter"
	"strings"

	"github.com/taylorskalyo/goreader/epub"
)

type Content struct {
	Text     string
	Metadata map[string]any
}

func Iterate(file string) iter.Seq[Content] {
	return func(yield func(Content) bool) {
		// Open the EPUB file
		book, err := epub.OpenReader(file)
		if err != nil {
			return
		}
		defer book.Close()

		// Get the rootfile (main content package)
		if len(book.Rootfiles) == 0 {
			return
		}
		rootfile := book.Rootfiles[0]

		// Iterate through all items in the spine (reading order)
		for _, itemref := range rootfile.Spine.Itemrefs {
			if itemref.Item == nil {
				continue
			}

			// Open and read the item content
			rc, err := itemref.Item.Open()
			if err != nil {
				continue
			}
			defer rc.Close()

			body, err := io.ReadAll(rc)
			if err != nil {
				continue
			}

			// Convert body to string and extract text from HTML
			text := extractText(string(body))

			// Split into paragraphs
			paragraphs := strings.Split(text, "\n\n")

			// Accumulate paragraphs into ~1000 character chunks
			var currentChunk strings.Builder
			for _, para := range paragraphs {
				para = strings.TrimSpace(para)
				if para == "" {
					continue
				}

				// If adding this paragraph would exceed 1000 chars and we already have content,
				// yield the current chunk and start a new one
				if currentChunk.Len() > 0 && currentChunk.Len()+len(para)+2 > 1000 {
					if !yield(Content{
						Text: strings.TrimSpace(currentChunk.String()),
						Metadata: map[string]any{
							"file":  file,
							"title": rootfile.Title,
						},
					}) {
						return
					}
					currentChunk.Reset()
				}

				// Add paragraph to current chunk
				if currentChunk.Len() > 0 {
					currentChunk.WriteString("\n\n")
				}
				currentChunk.WriteString(para)
			}

			// Yield any remaining content
			if currentChunk.Len() > 0 {
				if !yield(Content{
					Text: strings.TrimSpace(currentChunk.String()),
					Metadata: map[string]any{
						"file":  file,
						"title": rootfile.Title,
					},
				}) {
					return
				}
			}
		}
	}
}

// extractText removes HTML tags and extracts plain text
func extractText(html string) string {
	var result strings.Builder
	inTag := false
	inScript := false
	inStyle := false

	for i := 0; i < len(html); i++ {
		if html[i] == '<' {
			inTag = true
			// Check for script or style tags
			if i+7 < len(html) && strings.ToLower(html[i:i+7]) == "<script" {
				inScript = true
			} else if i+6 < len(html) && strings.ToLower(html[i:i+6]) == "<style" {
				inStyle = true
			} else if i+8 < len(html) && strings.ToLower(html[i:i+8]) == "<br" {
				result.WriteString("\n")
			} else if i+3 < len(html) && strings.ToLower(html[i:i+3]) == "<p" {
				if result.Len() > 0 && !strings.HasSuffix(result.String(), "\n\n") {
					result.WriteString("\n\n")
				}
			}
		} else if html[i] == '>' {
			inTag = false
			if i+9 < len(html) && strings.ToLower(html[i-8:i+1]) == "</script>" {
				inScript = false
			} else if i+8 < len(html) && strings.ToLower(html[i-7:i+1]) == "</style>" {
				inStyle = false
			} else if i+4 < len(html) && strings.ToLower(html[i-3:i+1]) == "</p>" {
				result.WriteString("\n\n")
			}
		} else if !inTag && !inScript && !inStyle {
			result.WriteRune(rune(html[i]))
		}
	}

	// Clean up excessive whitespace
	text := result.String()
	// Replace multiple spaces with single space
	text = strings.Join(strings.Fields(text), " ")
	// Normalize line breaks
	lines := strings.Split(text, "\n")
	var cleanLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleanLines = append(cleanLines, line)
		}
	}
	text = strings.Join(cleanLines, "\n\n")

	return text
}
