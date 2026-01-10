package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

type CheckedMod struct {
	Found 			bool

	LocalFile		File
	Mod				Mod
	ValidVersion	ModFile
	
	Matched 		bool
}

func checkMod(f File) (CheckedMod, error) {
	output := CheckedMod{Found: false}
	var ok bool

	if !f.Filled {
		output.LocalFile, ok = getFile(f.Path)
		if !ok {
			return output, errors.New("file " + f.Path + " not found")
		}
	} else {
		output.LocalFile = f
	}

	output.Mod, ok = getMod(output.LocalFile.Hash)
	if !ok {
		return output, errors.New("mod not found (" + output.LocalFile.Path + ")")
	}

	for i := range output.Mod.Files {
		if (output.Mod.Files[i].Hashes["sha512"] == output.LocalFile.Hash &&
			output.Mod.Files[i].Size == output.LocalFile.Size) {
				output.Matched = true
				output.ValidVersion = output.Mod.Files[i]
				break
			}
	}

	output.Found = true
	return output, nil
}

func (c CheckedMod) print() {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(string(b))
	}
}