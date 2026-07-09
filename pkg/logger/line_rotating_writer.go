package logger

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"sync"

	"gopkg.in/natefinch/lumberjack.v2"
)

type lineRotatingWriter struct {
	mu       sync.Mutex
	writer   *lumberjack.Logger
	filename string
	maxLines int
	lines    int
}

func newLineRotatingWriter(writer *lumberjack.Logger, filename string, maxLines int) (io.Writer, error) {
	if maxLines <= 0 {
		return writer, nil
	}

	lines, err := countFileLines(filename)
	if err != nil {
		return nil, err
	}

	lineWriter := &lineRotatingWriter{
		writer:   writer,
		filename: filename,
		maxLines: maxLines,
		lines:    lines,
	}
	if lineWriter.lines >= lineWriter.maxLines {
		if err := lineWriter.rotateLocked(); err != nil {
			return nil, err
		}
	}

	return lineWriter, nil
}

func (w *lineRotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	lines := linesInWrite(p)
	if w.lines > 0 && w.lines+lines > w.maxLines {
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
	}

	n, err := w.writer.Write(p)
	w.lines += linesInWrite(p[:n])
	if w.lines >= w.maxLines {
		if rotateErr := w.rotateLocked(); rotateErr != nil && err == nil {
			err = rotateErr
		}
	}

	return n, err
}

func (w *lineRotatingWriter) rotateLocked() error {
	if err := w.writer.Rotate(); err != nil {
		return err
	}
	w.lines = 0
	return nil
}

func linesInWrite(p []byte) int {
	if len(p) == 0 {
		return 0
	}

	lines := bytes.Count(p, []byte{'\n'})
	if p[len(p)-1] != '\n' {
		lines++
	}
	return lines
}

func countFileLines(filename string) (int, error) {
	file, err := os.Open(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	lines := 0
	for {
		part, err := reader.ReadBytes('\n')
		if len(part) > 0 {
			lines++
		}
		if err == nil {
			continue
		}
		if errors.Is(err, io.EOF) {
			break
		}
		return 0, err
	}

	return lines, nil
}
