// SPDX-FileCopyrightText: 2024 Shun Sakai
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/zeebo/blake3"
)

func TestHashFileMultipleChunks(t *testing.T) {
	t.Parallel()

	filename := filepath.Join(t.TempDir(), "input")
	data := bytes.Repeat([]byte("1234567"), 100_001)
	if err := os.WriteFile(filename, data, 0o600); err != nil {
		t.Fatal(err)
	}

	digest, err := hashFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	want := blake3.Sum512(data)
	var got [64]byte

	if _, err := digest.Read(got[:]); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("expected %x, got %x", want, got)
	}
}

func TestEscapeFilename(t *testing.T) {
	t.Parallel()

	filename, escaped := escapeFilename("README.md")
	if filename != "README.md" {
		t.Errorf("expected filename `%v`, got `%v`", "README.md", filename)
	}

	if escaped {
		t.Error("unexpected escaped filename")
	}
}

func TestEscapeFilenameEscaped(t *testing.T) {
	t.Parallel()

	filename, escaped := escapeFilename("CODE\\_OF\n_CONDUCT\r.md")
	if filename != "CODE\\\\_OF\\n_CONDUCT\\r.md" {
		t.Errorf("expected filename `%v`, got `%v`", "CODE\\\\_OF\\n_CONDUCT\\r.md", filename)
	}

	if !escaped {
		t.Error("unexpected unescaped filename")
	}
}
