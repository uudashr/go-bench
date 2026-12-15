package bench_test

import (
	"bytes"
	_ "embed"
	"io"
	"os"
	"strings"
	"testing"
)

const jsonFile = "testdata/json/error.json"

func openJSONFile(b *testing.B) *os.File {
	b.Helper()

	f, err := os.Open(jsonFile)
	if err != nil {
		b.Fatal(err)
	}

	b.Cleanup(func() { f.Close() })

	return f
}

func BenchmarkReadReader_readAllJSONString(b *testing.B) {
	f := openJSONFile(b)

	for b.Loop() {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			b.Fatal(err)
		}

		out, err := io.ReadAll(f)
		if err != nil {
			b.Fatal(err)
		}

		strSink = string(out)
	}
}

func BenchmarkReadReader_stringsBuilderJSON(b *testing.B) {
	f := openJSONFile(b)

	for b.Loop() {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			b.Fatal(err)
		}

		var sb strings.Builder
		_, err := io.Copy(&sb, f)
		if err != nil {
			b.Fatal(err)
		}

		strSink = sb.String()
	}
}

func BenchmarkReadReader_bytesBufferJSONString(b *testing.B) {
	f := openJSONFile(b)

	for b.Loop() {
		var buf bytes.Buffer
		_, err := buf.ReadFrom(f)
		if err != nil {
			b.Fatal(err)
		}

		strSink = buf.String()
	}
}
