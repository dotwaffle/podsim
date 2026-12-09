package project

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
)

// ErrFileTooLarge is returned when a project input exceeds MaxFileBytes.
var ErrFileTooLarge = fmt.Errorf("project exceeds the %d MiB input bound", MaxFileBytes>>20)

// ReadFile opens path and decodes one project JSON value within MaxFileBytes.
func ReadFile(path string) (Config, error) {
	file, err := os.Open(path) // #nosec G304 G703 -- The caller selects the local project file.
	if err != nil {
		return Config{}, fmt.Errorf("open project %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	return Decode(file)
}

// Decode reads at most MaxFileBytes from r and decodes one project JSON value.
// It reads one byte past MaxFileBytes to reject oversized pipes or growing
// files. A JSON syntax error before a read error takes precedence over the
// read error.
func Decode(r io.Reader) (Config, error) {
	data, readErr := io.ReadAll(io.LimitReader(r, MaxFileBytes+1))
	if len(data) > MaxFileBytes {
		return Config{}, ErrFileTooLarge
	}
	var source io.Reader = bytes.NewReader(data)
	if readErr != nil {
		source = io.MultiReader(source, failedReader{err: readErr})
	}
	return decodeReader(source)
}

// DecodeBytes decodes one project JSON value from data using exact-case member
// matching and unknown-member rejection.
func DecodeBytes(data []byte) (Config, error) {
	if len(data) > MaxFileBytes {
		return Config{}, ErrFileTooLarge
	}
	return decodeReader(bytes.NewReader(data))
}

func decodeReader(r io.Reader) (Config, error) {
	decoder := jsontext.NewDecoder(r, json.DefaultOptionsV1(), jsonv2.MatchCaseInsensitiveNames(false), jsonv2.RejectUnknownMembers(true))
	var config Config
	if err := jsonv2.UnmarshalDecode(decoder, &config); err != nil {
		return Config{}, err
	}
	if _, err := decoder.ReadToken(); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("expected one JSON value")
	}
	return config, nil
}

type failedReader struct{ err error }

func (f failedReader) Read([]byte) (int, error) { return 0, f.err }
