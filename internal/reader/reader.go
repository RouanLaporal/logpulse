package reader

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

const MaxBytesPerLine = 1 << 20

var ErrMaxLineSizeExceeded = errors.New("maximum line size exceeded")

func ReadLines(name string, processLine func(line string) error) error {
	file, err := os.Open(name)
	if err != nil {
		return fmt.Errorf("error when opening file: %w", err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	var lineCumulated bytes.Buffer

	for {
		lineRead, err := reader.ReadSlice('\n')

		if errors.Is(err, bufio.ErrBufferFull) {
			lineCumulated.Write(lineRead)
			if lineCumulated.Len() > MaxBytesPerLine+2 {
				return ErrMaxLineSizeExceeded
			}
			continue
		}

		if err == io.EOF {
			lineCumulated.Write(lineRead)
			if lineCumulated.Len() > MaxBytesPerLine {
				return ErrMaxLineSizeExceeded
			}
			if lineCumulated.Len() == 0 {
				return nil
			}
			err = processLine(lineCumulated.String())
			if err != nil {
				return fmt.Errorf("error processing line: %w", err)
			}
			lineCumulated.Truncate(0)
			break
		}

		if err != nil {
			return fmt.Errorf("error: %w", err)
		}

		lineCumulated.Write(lineRead)
		deleteEndLine(&lineCumulated)
		if lineCumulated.Len() > MaxBytesPerLine {
			return ErrMaxLineSizeExceeded
		}
		err = processLine(lineCumulated.String())
		if err != nil {
			return fmt.Errorf("error processing line: %w", err)
		}
		lineCumulated.Truncate(0)
		continue
	}
	return nil
}

func deleteEndLine(b *bytes.Buffer) {
	deleteCharacter(b, '\n')
	deleteCharacter(b, '\r')
}

func deleteCharacter(b *bytes.Buffer, c byte) {
	if b.Len() == 0 {
		return
	}

	lastByte := b.Bytes()[b.Len()-1]
	if lastByte == c {
		b.Truncate(b.Len() - 1)
	}
}
