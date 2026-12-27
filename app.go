// SPDX-FileCopyrightText: 2024 Shun Sakai
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zeebo/blake3"
)

func openInput(filename string) (io.ReadCloser, error) {
	if filename == "-" {
		return io.NopCloser(os.Stdin), nil
	}

	return os.Open(filename)
}

func hashFile(filename string) (*blake3.Digest, error) {
	input, err := openInput(filename)
	if err != nil {
		return nil, err
	}

	hasher := blake3.New()
	_, err = io.Copy(hasher, input)
	closeErr := input.Close()

	if err != nil {
		return nil, err
	}

	if closeErr != nil {
		return nil, closeErr
	}

	return hasher.Digest(), nil
}

func escapeFilename(filename string) (string, bool) {
	escaped := false

	escapedFilename := strconv.Quote(filename)
	escapedFilename = strings.Trim(escapedFilename, "\"")

	if escapedFilename != filename {
		filename = escapedFilename
		escaped = true
	}

	return filename, escaped
}

func run(cmd *cobra.Command, args []string) (bool, error) {
	isSucceeded := true

	if opt.generateCompletion != "" {
		err := genCompletion(cmd, opt.generateCompletion)
		if err != nil {
			return isSucceeded, err
		}

		return isSucceeded, nil
	}

	if len(args) == 0 {
		args = append(args, "-")
	}

	if opt.check {
		unformattedLines := 0
		numReadFailures := 0
		matchedChecksums := 0
		mismatchedChecksums := 0

		for _, checksumFile := range args {
			input, err := openInput(checksumFile)
			if err != nil {
				return isSucceeded, err
			}

			scanner := bufio.NewScanner(input)
			lineNumber := 0

			for scanner.Scan() {
				line := scanner.Text()
				lineNumber++

				checksum, err := parseChecksum(line)
				if err != nil {
					unformattedLines++

					if opt.strict {
						isSucceeded = false
					}

					if opt.warn {
						fmt.Fprintf(
							os.Stderr,
							"gb3sum: %v: %v: improperly formatted BLAKE3 checksum line\n",
							checksumFile,
							lineNumber,
						)
					}

					continue
				}

				digest, err := hashFile(checksum.unescapedFilename)
				if err != nil {
					numReadFailures++

					if !opt.ignoreMissing {
						isSucceeded = false

						fmt.Fprintf(os.Stderr, "gb3sum: %v\n", err)
					}

					continue
				}

				out := make([]byte, len(checksum.digest))
				if _, err := digest.Read(out); err != nil {
					panic(err)
				}

				if slices.Equal(checksum.digest, out) {
					matchedChecksums++

					if !opt.quiet {
						fmt.Printf("%v: OK\n", checksum.escapedFilename)
					}
				} else {
					mismatchedChecksums++
					isSucceeded = false

					if !opt.status {
						fmt.Printf("%v: FAILED\n", checksum.escapedFilename)
					}
				}
			}

			closeErr := input.Close()
			if err := scanner.Err(); err != nil {
				return isSucceeded, err
			}

			if closeErr != nil {
				return isSucceeded, closeErr
			}

			if !opt.status {
				switch unformattedLines {
				case 0:
					break
				case 1:
					fmt.Fprintf(
						os.Stderr,
						"gb3sum: WARNING: %v line is improperly formatted\n",
						unformattedLines,
					)
				default:
					fmt.Fprintf(
						os.Stderr,
						"gb3sum: WARNING: %v lines are improperly formatted\n",
						unformattedLines,
					)
				}

				if !opt.ignoreMissing {
					switch numReadFailures {
					case 0:
						break
					case 1:
						fmt.Fprintf(
							os.Stderr,
							"gb3sum: WARNING: %v listed file could not be read\n",
							numReadFailures,
						)
					default:
						fmt.Fprintf(
							os.Stderr,
							"gb3sum: WARNING: %v listed files could not be read\n",
							numReadFailures,
						)
					}
				}

				switch mismatchedChecksums {
				case 0:
					break
				case 1:
					fmt.Fprintf(
						os.Stderr,
						"gb3sum: WARNING: %v computed checksum did NOT match\n",
						mismatchedChecksums,
					)
				default:
					fmt.Fprintf(
						os.Stderr,
						"gb3sum: WARNING: %v computed checksums did NOT match\n",
						mismatchedChecksums,
					)
				}

				if opt.ignoreMissing && (matchedChecksums == 0) {
					isSucceeded = false

					fmt.Fprintf(os.Stderr, "gb3sum: %v: no file was verified\n", checksumFile)
				}
			}
		}
	} else {
		out := make([]byte, opt.length)

		for _, filename := range args {
			digest, err := hashFile(filename)
			if err != nil {
				return isSucceeded, err
			}

			clear(out)

			if _, err := digest.Read(out); err != nil {
				panic(err)
			}

			var output string

			filename, escaped := escapeFilename(filename)
			if escaped {
				output = "\\"
			}

			if opt.tag {
				output += writeTaggedChecksum(filename, out)
			} else {
				output += writeUntaggedChecksum(filename, out)
			}

			fmt.Println(output)
		}
	}

	return isSucceeded, nil
}
