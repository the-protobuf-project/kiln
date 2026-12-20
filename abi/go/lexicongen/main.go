// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Command lexicongen builds lexicon/data/lexicon.binpb, the kiln.lexicon.v1
// Bundle that package lexicon embeds, from the pinned Open English WordNet
// release (its WNDB files) and the curated lists and naming rules in
// abi/lexicon. From abi/go:
//
//	go run ./lexicongen                      # download, verify, build
//	go run ./lexicongen --src FILE.zip       # use a local copy of the release
//	go run ./lexicongen --json FILE.json     # also dump the bundle as JSON
//
// The release is checked against its pinned sha256 before it is read. The
// bundle is encoded deterministically: the same inputs give the same bytes.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// The pinned release: Open English WordNet, 2026 edition, WNDB files.
const (
	releaseURL    = "https://github.com/globalwordnet/english-wordnet/releases/download/2026-edition/english-wordnet-2026.zip"
	releaseSHA256 = "8a53511788bc8c93192bb4abb27a9a0bc257cebe09bfece2a1f6b364d350fb20"
	releaseDir    = "oewn2026/"
)

func main() {
	src := flag.String("src", "", "local copy of the release zip (default: download it)")
	curated := flag.String("curated", filepath.Join("..", "lexicon", "en.txtpb"), "curated lexicon, a Lexicon in text format")
	naming := flag.String("naming", filepath.Join("..", "lexicon", "naming.en.txtpb"), "naming rules, a NamingRules in text format")
	out := flag.String("out", filepath.Join("lexicon", "data", "lexicon.binpb"), "output file")
	jsonOut := flag.String("json", "", "also write the bundle as JSON to this file")
	flag.Parse()
	if err := run(*src, *curated, *naming, *out, *jsonOut); err != nil {
		fmt.Fprintln(os.Stderr, "lexicongen:", err)
		os.Exit(1)
	}
}

func run(src, curatedPath, namingPath, out, jsonOut string) error {
	raw, err := fetch(src)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	if got := hex.EncodeToString(sum[:]); got != releaseSHA256 {
		return fmt.Errorf("sha256 of release is %s, want %s", got, releaseSHA256)
	}
	files, err := unzip(raw)
	if err != nil {
		return err
	}
	db, err := parse(files)
	if err != nil {
		return err
	}
	curated, naming, err := readText(curatedPath, namingPath)
	if err != nil {
		return err
	}
	bundle := build(db, curated, naming)
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(bundle)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	if jsonOut != "" {
		j, err := protojson.MarshalOptions{Multiline: true, Indent: " "}.Marshal(bundle)
		if err != nil {
			return err
		}
		if err := os.WriteFile(jsonOut, j, 0o644); err != nil {
			return err
		}
	}
	lx := bundle.Lexicons[0]
	fmt.Printf("%s: %d bytes, %d lemmas, %d synonym groups, %d relations, %d rules\n",
		out, len(data), len(lx.Lemmas), len(lx.SynonymGroups), len(lx.Relations), len(bundle.NamingRules[0].Rules))
	return nil
}

func fetch(src string) ([]byte, error) {
	if src != "" {
		return os.ReadFile(src)
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(releaseURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", releaseURL, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// unzip returns the WNDB files of the release by base name.
func unzip(raw []byte) (map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		name, ok := strings.CutPrefix(f.Name, releaseDir)
		if !ok || name == "" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 64<<20))
		rc.Close()
		if err != nil {
			return nil, err
		}
		files[name] = b
	}
	for _, need := range []string{"index.noun", "data.noun", "noun.exc", "verb.exc"} {
		if files[need] == nil {
			return nil, fmt.Errorf("release has no %s", need)
		}
	}
	return files, nil
}
