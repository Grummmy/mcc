package main

import (
	"fmt"
	"os"
	"strings"
)

const testingDir string = "./"
var exe, _ = os.Executable()

func main() {
	forEachFile(testingDir,
		func(f File) error {
			if f.Path == exe {
				return nil
			}

			cm, err := checkMod(f)

			if err != nil && !strings.HasPrefix(err.Error(), "mod not found") {
				return err
			}

			fmt.Println()
			if cm.Matched {
				fmt.Printf("\x1b[32;1m[✓]\x1b[0m VALID %v\n   %v (%v)\n   %v - %v\n", cm.LocalFile.Name, cm.ValidVersion.Filename, cm.Mod.Downloads, cm.Mod.GameVersions, cm.Mod.Loaders)
			} else {
				fmt.Printf("\x1b[31;1m[✗]\x1b[0m SUS %v :\n", cm.LocalFile.Name)
			}
			return nil
		},
		func(err error) {
			fmt.Println("\n\x1b[33;1m[!]\x1b[0m ERROR", err)
		},
	)

	fmt.Print("\n\nPress ENTER to exit... ")
	fmt.Scanln()
}
