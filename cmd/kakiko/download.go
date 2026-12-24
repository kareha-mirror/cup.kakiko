package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"tea.kareha.org/cup/kakiko/internal/skk"
)

const dictURL = "https://tea.kareha.org/cup/nonkakiko/raw/branch/main/dict/nonkakiko-dict-modern-large.cdb"
const legacyDictURL = "https://tea.kareha.org/cup/nonkakiko/raw/branch/main/dict/nonkakiko-dict-legacy-large.cdb"

func getHTTP(u *url.URL) ([]byte, error) {
	resp, err := http.Get(u.String())
	if err != nil {
		return []byte{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return []byte{}, fmt.Errorf("not ok")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []byte{}, err
	}

	return body, nil
}

func downloadDictionary(dir string, durl string) error {
	path := filepath.Join(dir, skk.DownloadedDictName)
	err := os.MkdirAll(filepath.Dir(path), 0777)
	if err != nil {
		return err
	}

	u, err := url.Parse(durl)
	if err != nil {
		return err
	}

	fmt.Printf("Downloading dictionary..\n")
	body, err := getHTTP(u)
	if err != nil {
		return err
	}

	temp := path + ".temp"
	err = os.WriteFile(temp, body, 0666)
	if err != nil {
		return err
	}
	if err = os.Rename(temp, path); err != nil {
		return err
	}
	fmt.Printf("Done.\n")

	return nil
}
