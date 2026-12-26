package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"tea.kareha.org/cup/termi/lock"
	"tea.kareha.org/cup/termi/shutil"

	"tea.kareha.org/cup/kakiko"
	"tea.kareha.org/cup/kakiko/dict"
	"tea.kareha.org/cup/kakiko/internal/fep"
	"tea.kareha.org/cup/kakiko/internal/skk"
)

const (
	appName = "kakiko"
	failure = 1
)

func realMain() (totalErr error) {
	var cfgDir string
	var version bool
	var license bool
	var extended bool
	var unlock bool
	var download bool
	var downloadLegacy bool
	var noDict bool
	var pureExtended bool

	// parse options
	flag.StringVar(&cfgDir, "d", "", "config directory")
	flag.BoolVar(&version, "version", false, "show version info")
	flag.BoolVar(&license, "license", false, "show license info")
	flag.BoolVar(&extended, "extended", false, "use extended dictionary")
	flag.BoolVar(&unlock, "unlock", false, "unlock")
	flag.BoolVar(&download, "download", false, "download large dictionary")
	flag.BoolVar(
		&downloadLegacy,
		"download-legacy",
		false,
		"download legacy large dictionary",
	)
	flag.BoolVar(&noDict, "no-dict", false, "load none of built-in dictionaries")
	flag.BoolVar(
		&pureExtended,
		"pure-extended",
		false,
		"use extended dictionary exclusively",
	)
	flag.Parse()

	if cfgDir == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		// default config directory
		cfgDir = filepath.Join(dir, appName)
	}

	quickExit := false

	if version {
		fmt.Print(`
kakiko 0.0.0 (development version)
Licensed under the MIT License.
Contains third-party dictionary data.
See kakiko -license for details.
`)
		quickExit = true
	}

	if license {
		fmt.Print("kakiko\n\n")
		fmt.Print(kakiko.License)
		fmt.Print("\nEmbedded dictionary data\n\n")
		fmt.Print(dict.License)
		quickExit = true
	}

	if unlock {
		err := lock.ForceUnlock(cfgDir)
		if err != nil {
			return err
		}
		fmt.Println("Lock has been removed.")
		quickExit = true
	}

	if download {
		err := downloadDictionary(cfgDir, modernDictURL)
		if err != nil {
			return err
		}
		quickExit = true
	}

	if downloadLegacy {
		err := downloadDictionary(cfgDir, legacyDictURL)
		if err != nil {
			return err
		}
		quickExit = true
	}

	if quickExit {
		// quick exit when unlock or download is issued
		return nil
	}

	// duplication guard
	if os.Getenv("KAKIKO") != "" {
		return fmt.Errorf("already running")
	}
	os.Setenv("KAKIKO", appName)

	args := flag.Args()

	var command string
	var arguments []string
	if len(args) < 1 {
		command = shutil.Path()
	} else {
		command = args[0]
	}
	if len(args) > 1 {
		arguments = args[1:]
	}

	dicts := []string{}
	if !noDict {
		if !pureExtended {
			dicts = append(dicts, dict.Base)
		}
		if extended || pureExtended {
			dicts = append(dicts, dict.Extended)
		}
	}
	en, err := skk.NewEngine(dicts)
	if err != nil {
		return err
	}

	f, err := fep.Init(cfgDir, en, command, arguments...)
	if err != nil {
		return err
	}
	defer func() {
		if err := f.Finish(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()

	// enter main loop of FEP
	if err := f.Main(); err != nil {
		return err
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
