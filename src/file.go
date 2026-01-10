package main

import (
	"crypto/sha512"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type File struct {
	Name 	string
	Path 	string
	Hash 	string
	Size 	int64
	Filled	bool
}

func getFile(filename string) (File, bool) {
	f, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
		return File{}, false
	}
	defer f.Close()

	var file File
	file.Name = filename
	
	stat, _ := f.Stat()
	file.Size = stat.Size()
	file.Hash = getSha512(f)

	absPath, _ := filepath.Abs(filename)
	file.Path = absPath
	
	file.Filled = true
	return file, true
}

func (f File) print() {
	fmt.Printf("%v <%v>\n", f.Name, f.Size)
	fmt.Println(f.Path)
	fmt.Println(f.Hash)
}

func getSha512(f *os.File) string {
	h := sha512.New()
	if _, err := io.Copy(h, f); err != nil {
		fmt.Println(err)
	}

	return fmt.Sprintf("%x", h.Sum(nil))
}


func forEachFile(dir string, handler func(File) error, errHandler func(error)) (error, int, int) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		fmt.Printf("Error occured while getting abs path of dir (%v): %v\n", dir,  err)
		return err, 0, -1
	}

	files, err := os.ReadDir(absDir)
	if err != nil {
		fmt.Println("Error occured while reading dir:", err)
		return err, 0, len(files)
	}

	success := 0
	
	for _, file := range files {
		f, _ := getFile(absDir + string(filepath.Separator) + file.Name())
		err = handler(f)

		if err != nil {
			errHandler(err)
		} else {
			success ++
		}
	}

	return nil, success, len(files)
}