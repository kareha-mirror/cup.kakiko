package main

import (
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

const appName = "kakiko"

func fatal(a ...any) {
	fmt.Fprintln(os.Stderr, a...)
	os.Exit(1)
}

func getConfigDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		fatal(err)
	}
	return filepath.Join(dir, appName)
}

func main() {
	configDir := flag.String("d", "", "config directory")
	version := flag.Bool("version", false, "show version info")
	license := flag.Bool("license", false, "show license info")
	extended := flag.Bool("extended", false, "use extended dictionary")
	unlock := flag.Bool("unlock", false, "unlock")
	download := flag.Bool("download", false, "download dictionary")
	noDict := flag.Bool("no-dict", false, "load none of built-in dictionaries")
	flag.Parse()

	if *configDir == "" {
		*configDir = getConfigDir()
	}

	if *version {
		fmt.Print(`
kakiko 0.0.0 (development version)
Licensed under the MIT License.
Contains third-party dictionary data.
See kakiko -license for details.
`)
		return
	}

	if *license {
		fmt.Print("kakiko\n\n")
		fmt.Print(kakiko.License)
		fmt.Print("\nEmbedded dictionary data\n\n")
		fmt.Print(dict.License)
		return
	}

	if *unlock {
		err := lock.ForceUnlock(*configDir)
		if err != nil {
			fatal(err)
		}
		fmt.Println("Lock has been removed.")
		return
	}

	if *download {
		err := downloadDictionary(*configDir)
		if err != nil {
			fatal(err)
		}
		return
	}

	// duplication guard
	if os.Getenv("KAKIKO_RUNNING") != "" {
		fatal("already running")
	}
	os.Setenv("KAKIKO_RUNNING", "1")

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
	if !*noDict {
		dicts = append(dicts, dict.Base)
		if *extended {
			dicts = append(dicts, dict.Extended)
		}
	}
	en := skk.NewEngine(dicts)

	f, err := fep.Init(*configDir, en, command, arguments...)
	if err != nil {
		fatal(err)
	}
	defer func() {
		err := f.Finish()
		if err != nil {
			fatal(err)
		}
	}()

	f.Main()
}
