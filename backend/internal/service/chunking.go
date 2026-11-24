package service

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ChunkOptions struct {
	Strategy       string
	MaxChars       int
	OverlapPercent int
	RemoveURLs     bool
	RemoveEmails   bool
	FoldWhitespace bool
}

type TextChunk struct {
	Sequence    int
	Text        string
	StartChar   int
	EndChar     int
	HeadingPath []string
}

var (
	chunkURLPattern   = regexp.MustCompile(`(?i)https?://[^\s<>]+`)
	chunkEmailPattern = regexp.MustCompile(`(?i)[a-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+`)
)

func ChunkDocument(source string, options ChunkOptions) (string, []TextChunk, error) {
	if !utf8.ValidString(source) {
		return "", nil, errors.New("source text is not valid UTF-8")
	}
	strategy := options.Strategy
	if strategy == "" {
		strategy = "auto"
	}
	if strategy != "auto" && strategy != "custom" && strategy != "hierarchy" {
		return "", nil, errors.New("unsupported chunk strategy")
	}
	if strategy == "custom" && (options.MaxChars < 100 || options.MaxChars > 2000 || options.OverlapPercent < 0 || options.OverlapPercent > 50) {
		return "", nil, errors.New("invalid custom chunk bounds")
	}
	preprocessed := source
	if options.RemoveURLs {
		preprocessed = chunkURLPattern.ReplaceAllString(preprocessed, " ")
	}
	if options.RemoveEmails {
		preprocessed = chunkEmailPattern.ReplaceAllString(preprocessed, " ")
	}
	if options.FoldWhitespace {
		preprocessed = foldWhitespacePreservingLines(preprocessed)
	}
	if preprocessed == "" || strings.TrimSpace(preprocessed) == "" {
		return preprocessed, []TextChunk{}, nil
	}
	if strategy == "hierarchy" {
		chunks := hierarchyChunks(preprocessed)
		return preprocessed, chunks, nil
	}
	maxChars, overlap := 800, 80
	if strategy == "custom" {
		maxChars = options.MaxChars
		overlap = maxChars * options.OverlapPercent / 100
	}
	return preprocessed, chunkRange([]rune(preprocessed), 0, utf8.RuneCountInString(preprocessed), maxChars, overlap, nil), nil
}

func foldWhitespacePreservingLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.Join(lines, "\n")
}

func hierarchyChunks(text string) []TextChunk {
	runes := []rune(text)
	type section struct {
		start, end int
		path       []string
	}
	sections := make([]section, 0)
	path := make([]string, 0, 6)
	sectionStart := 0
	lineStart := 0
	for lineStart <= len(runes) {
		lineEnd := lineStart
		for lineEnd < len(runes) && runes[lineEnd] != '\n' {
			lineEnd++
		}
		line := string(runes[lineStart:lineEnd])
		level, title := markdownHeading(line)
		if level > 0 {
			if sectionStart < lineStart && strings.TrimSpace(string(runes[sectionStart:lineStart])) != "" {
				sections = append(sections, section{start: sectionStart, end: lineStart, path: append([]string(nil), path...)})
			}
			if len(path) >= level {
				path = path[:level-1]
			}
			path = append(path, title)
			sectionStart = lineEnd
		}
		if lineEnd == len(runes) {
			break
		}
		lineStart = lineEnd + 1
	}
	if sectionStart < len(runes) && strings.TrimSpace(string(runes[sectionStart:])) != "" {
		sections = append(sections, section{start: sectionStart, end: len(runes), path: append([]string(nil), path...)})
	}
	if len(sections) == 0 {
		return chunkRange(runes, 0, len(runes), 800, 80, nil)
	}
	chunks := make([]TextChunk, 0)
	for _, current := range sections {
		chunks = append(chunks, chunkRange(runes, current.start, current.end, 800, 80, current.path)...)
	}
	for i := range chunks {
		chunks[i].Sequence = i + 1
	}
	return chunks
}

func markdownHeading(line string) (int, string) {
	trimmed := strings.TrimLeft(line, " \t")
	level := 0
	for level < len(trimmed) && level < 6 && trimmed[level] == '#' {
		level++
	}
	if level == 0 || level < len(trimmed) && trimmed[level] != ' ' && trimmed[level] != '\t' {
		return 0, ""
	}
	return level, strings.TrimSpace(trimmed[level:])
}

func chunkRange(runes []rune, rangeStart, rangeEnd, maxChars, overlap int, headings []string) []TextChunk {
	chunks := make([]TextChunk, 0)
	for start := rangeStart; start < rangeEnd; {
		end := start + maxChars
		if end > rangeEnd {
			end = rangeEnd
		} else {
			minimum := start + maxChars*3/4
			if minimum < start+overlap+1 {
				minimum = start + overlap + 1
			}
			end = preferredChunkBoundary(runes, start, end, minimum)
		}
		trimStart, trimEnd := start, end
		for trimStart < trimEnd && unicode.IsSpace(runes[trimStart]) {
			trimStart++
		}
		for trimEnd > trimStart && unicode.IsSpace(runes[trimEnd-1]) {
			trimEnd--
		}
		if trimStart < trimEnd {
			chunks = append(chunks, TextChunk{
				Sequence: len(chunks) + 1, Text: string(runes[trimStart:trimEnd]),
				StartChar: trimStart, EndChar: trimEnd, HeadingPath: append([]string(nil), headings...),
			})
		}
		if end >= rangeEnd {
			break
		}
		next := end - overlap
		if next <= start {
			next = end
		}
		for next < end && unicode.IsSpace(runes[next]) {
			next++
		}
		if next <= start {
			next = end
		}
		start = next
	}
	return chunks
}

func preferredChunkBoundary(runes []rune, start, target, minimum int) int {
	if target >= len(runes) {
		return len(runes)
	}
	for _, delimiter := range [][]rune{{'\n', '\n'}, {'\n'}, {'.'}, {'!'}, {'?'}, {'。'}, {'！'}, {'？'}} {
		found := -1
		for i := minimum; i < target; i++ {
			if i+len(delimiter) > target {
				break
			}
			matches := true
			for j := range delimiter {
				if runes[i+j] != delimiter[j] {
					matches = false
					break
				}
			}
			if matches {
				found = i + len(delimiter)
			}
		}
		if found > minimum {
			return found
		}
	}
	return target
}
