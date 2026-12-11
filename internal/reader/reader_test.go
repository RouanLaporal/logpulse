package reader

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestReadNonExistentFile(t *testing.T) {
	dir := t.TempDir()
	missingFile := filepath.Join(dir, "inexistant.log")
	err := ReadLines(missingFile, func(line string) error { return nil })
	if err != nil {
		t.Fatal("error should not be nil")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Got: %v", err)
	}
}

func TestReadEmptyFile(t *testing.T) {
	dir := t.TempDir()
	emtpyFile := filepath.Join(dir, "empty.log")
	err := os.WriteFile(emtpyFile, []byte(""), 0600)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	var processLine = func(line string) error {
		called = true
		return nil
	}
	err = ReadLines(emtpyFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("callBack should not be called")
	}
}

func TestReadLFLine(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	linuxFile := filepath.Join(dir, "linuxFile.log")
	err := os.WriteFile(linuxFile, []byte("Hello\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	expected := "Hello"
	called := false
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(linuxFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callBack should be called")
	}
	if readLine != expected {
		t.Errorf("expected: %s, got: %s", expected, readLine)
	}
}

func TestReadCRLFLine(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	windowsFile := filepath.Join(dir, "windowsFile.log")
	err := os.WriteFile(windowsFile, []byte("Hello\r\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	expected := "Hello"
	called := false
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(windowsFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callBack should be called")
	}
	if readLine != expected {
		t.Errorf("expected: %s, got: %s", expected, readLine)
	}
}

func TestReadMultipleLine(t *testing.T) {
	dir := t.TempDir()
	var readLine []string
	multipleLineFile := filepath.Join(dir, "multipleLineFile.log")
	err := os.WriteFile(multipleLineFile, []byte("hello\nworld\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	firstExpectedLine := "hello"
	secondExpectedLine := "world"

	called := 0
	var processLine = func(line string) error {
		called++
		readLine = append(readLine, line)
		return nil
	}
	err = ReadLines(multipleLineFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if called != 2 {
		t.Fatal("callBack should be called 2 times")
	}
	if len(readLine) != 2 {
		t.Errorf("expected: 2 lines read, got %d read", len(readLine))
	}
	if readLine[0] != firstExpectedLine {
		t.Errorf("expected: %s, got: %s", firstExpectedLine, readLine[0])
	}
	if readLine[1] != secondExpectedLine {
		t.Errorf("expected: %s, got: %s", secondExpectedLine, readLine[1])
	}
}

func TestReadLastLineWithoutDelimiter(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	lastLineWithoutDelimiterFile := filepath.Join(dir, "LastLineWithoutDelimiterFile.log")
	err := os.WriteFile(lastLineWithoutDelimiterFile, []byte("hello world"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	expected := "hello world"

	called := false
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(lastLineWithoutDelimiterFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callBack should be called")
	}
	if readLine != expected {
		t.Errorf("expected: %s, got: %s", expected, readLine)
	}
}

func TestReadEmptyLine(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	emptyLineFile := filepath.Join(dir, "emptyLineFile.log")
	err := os.WriteFile(emptyLineFile, []byte("\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	expected := ""
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(emptyLineFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callBack should be called")
	}
	if readLine != expected {
		t.Errorf("expected: %s, got: %s", expected, readLine)
	}
}

func TestReadLineExceededMaximumSize(t *testing.T) {
	dir := t.TempDir()
	lineExceededMaximumSizeFile := filepath.Join(dir, "LineExceededMaximumSizeFile.log")
	err := os.WriteFile(lineExceededMaximumSizeFile, bytes.Repeat([]byte("A"), MaxBytesPerLine+1), 0600)
	if err != nil {
		t.Fatal(err)
	}

	called := false
	var processLine = func(line string) error {
		called = true
		return nil
	}
	err = ReadLines(lineExceededMaximumSizeFile, processLine)
	if err == nil {
		t.Fatal("error should not be nil")
	}

	if !errors.Is(err, ErrMaxLineSizeExceeded) {
		t.Errorf("expected: %v, got: %v", ErrMaxLineSizeExceeded, err)
	}

	if called {
		t.Fatal("callBack should not be called")
	}

}

func TestReadLineCallBackReturnError(t *testing.T) {
	dir := t.TempDir()
	var readLine []string
	linuxFile := filepath.Join(dir, "linuxFile.log")
	err := os.WriteFile(linuxFile, []byte("Hello\nWorld\nAgain\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	expected := "Hello"
	expectedErr := errors.New("test error")
	called := 0
	var processLine = func(line string) error {
		called++
		readLine = append(readLine, line)
		return expectedErr
	}
	err = ReadLines(linuxFile, processLine)
	if err == nil {
		t.Fatal("error should not be null")
	}

	if called != 1 {
		t.Fatal("callBack should be once")
	}

	if len(readLine) != 1 {
		t.Errorf("expected: 1 line read, got %d read", len(readLine))
	}

	if readLine[0] != expected {
		t.Errorf("expected: %s, got: %s", expected, readLine)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatal(err)
	}
}

func TestReadLineAtMaximumSizeWithLF(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	content := [][]byte{bytes.Repeat([]byte("A"), MaxBytesPerLine), []byte("\n")}
	joinContent := bytes.Join(content, []byte(""))
	lineMaximumSizeLFFile := filepath.Join(dir, "LineExceededMaximumSizeFile.log")
	err := os.WriteFile(lineMaximumSizeLFFile, joinContent, 0600)
	if err != nil {
		t.Fatal(err)
	}

	called := false
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(lineMaximumSizeLFFile, processLine)
	if err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Fatal("callBack should be called")
	}
	expected := bytes.Repeat([]byte("A"), MaxBytesPerLine)
	if readLine != string(expected) {
		t.Errorf("expected : %s, got: %s", expected, readLine)
	}
}

func TestReadLineAtMaximumSizeWithCRLF(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	content := [][]byte{bytes.Repeat([]byte("A"), MaxBytesPerLine), []byte("\r\n")}
	joinContent := bytes.Join(content, []byte(""))
	lineMaximumSizeCRLFFile := filepath.Join(dir, "LineMaximumSizeCRLFFile.log")
	err := os.WriteFile(lineMaximumSizeCRLFFile, joinContent, 0600)
	if err != nil {
		t.Fatal(err)
	}

	called := false
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(lineMaximumSizeCRLFFile, processLine)
	if err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Fatal("callBack should be called")
	}
	expected := bytes.Repeat([]byte("A"), MaxBytesPerLine)
	if readLine != string(expected) {
		t.Errorf("expected : %s, got: %s", expected, readLine)
	}

}

func TestReadLineExceededMaximumSizeWithLF(t *testing.T) {
	dir := t.TempDir()
	content := [][]byte{bytes.Repeat([]byte("A"), MaxBytesPerLine+1), []byte("\n")}
	joinContent := bytes.Join(content, []byte(""))
	lineMaximumSizeLFFile := filepath.Join(dir, "LineExceededMaximumSizeFile.log")
	err := os.WriteFile(lineMaximumSizeLFFile, joinContent, 0600)
	if err != nil {
		t.Fatal(err)
	}

	called := false
	var processLine = func(line string) error {
		called = true
		return nil
	}
	err = ReadLines(lineMaximumSizeLFFile, processLine)
	if err == nil {
		t.Fatal("error should not be nil")
	}

	if !errors.Is(err, ErrMaxLineSizeExceeded) {
		t.Errorf("expected: %v, got: %v", ErrMaxLineSizeExceeded, err)
	}

	if called {
		t.Fatal("callBack should not be called")
	}
}

func TestReadLineExceededMaximumSizeWithCRLF(t *testing.T) {
	dir := t.TempDir()
	content := [][]byte{bytes.Repeat([]byte("A"), MaxBytesPerLine+1), []byte("\r\n")}
	joinContent := bytes.Join(content, []byte(""))
	lineMaximumSizeLFFile := filepath.Join(dir, "LineExceededMaximumSizeFile.log")
	err := os.WriteFile(lineMaximumSizeLFFile, joinContent, 0600)
	if err != nil {
		t.Fatal(err)
	}

	called := false
	var processLine = func(line string) error {
		called = true
		return nil
	}
	err = ReadLines(lineMaximumSizeLFFile, processLine)
	if err == nil {
		t.Fatal("error should not be nil")
	}

	if !errors.Is(err, ErrMaxLineSizeExceeded) {
		t.Errorf("expected: %v, got: %v", ErrMaxLineSizeExceeded, err)
	}

	if called {
		t.Fatal("callBack should not be called")
	}
}

func TestReadWithCRInTheMiddle(t *testing.T) {
	dir := t.TempDir()
	var readLine string
	linuxFile := filepath.Join(dir, "linuxFile.log")
	err := os.WriteFile(linuxFile, []byte("Hello\rWorld\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	expected := "Hello\rWorld"
	called := false
	var processLine = func(line string) error {
		called = true
		readLine = line
		return nil
	}
	err = ReadLines(linuxFile, processLine)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callBack should be called")
	}
	if readLine != expected {
		t.Errorf("expected: %s, got: %s", expected, readLine)
	}
}
func TestDeleteCharacter(t *testing.T) {
	var firstTestString string = "Hello\n"
	var SecondTestString string = "Hello\r\n"
	var buff bytes.Buffer
	firstTestbyteArray := []byte(firstTestString)
	secondTestbyteArray := []byte(SecondTestString)
	buff.Write(firstTestbyteArray)
	expected := "Hello"
	deleteCharacter(&buff, '\n')
	if buff.String() != expected {
		t.Errorf("Valeur obtenu : %s; attendu %s", buff.String(), expected)
	}

	buff.Truncate(0)
	buff.Write(secondTestbyteArray)
	deleteCharacter(&buff, '\n')
	deleteCharacter(&buff, '\r')
	if buff.String() != expected {
		t.Errorf("Valeur obtenu : %s; attendu %s", buff.String(), expected)
	}

	buff.Truncate(0)
	expected = ""
	deleteCharacter(&buff, '\n')
	deleteCharacter(&buff, '\r')
	if buff.String() != expected {
		t.Errorf("Valeur obtenu : %s; attendu %s", buff.String(), expected)
	}

	buff.Truncate(0)
	expected = "Hello"
	buff.Write([]byte(expected))
	deleteCharacter(&buff, '\n')
	deleteCharacter(&buff, '\r')
	if buff.String() != expected {
		t.Errorf("Valeur obtenu : %s; attendu %s", buff.String(), expected)
	}

}
