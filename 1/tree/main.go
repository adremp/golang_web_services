package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	elIndentStart = "├───"
	elIndentEnd   = "└───"
)

var rootPath = "."

func processDirEl(w io.Writer, name string, depthPrefix string, isLastEl bool) {
	// fmt.Fprintf(w, "\n[processDirEl] %v %v %v\n", name, depth, depthPrefix)
	if isLastEl {
		fmt.Fprint(w, depthPrefix, elIndentEnd, name, "\n")
	} else {
		fmt.Fprint(w, depthPrefix, elIndentStart, name, "\n")
	}
}

func dirTree(w io.Writer, path string, printFiles bool) error {
	return dirTreeNew(w, path, printFiles, "")
}

func fileterOnlyDirs(entries []os.DirEntry) []os.DirEntry {
	res := []os.DirEntry{}
	for _, el := range entries {
		if el.IsDir() {
			res = append(res, el)
		}
	}
	return res
}

func dirTreeNew(w io.Writer, path string, printFiles bool, prefix string) error {
	currDepth := strings.Count(path, string(filepath.Separator))
	file, err := os.Stat(path)
	if err != nil {
		return err
	}
	if file.IsDir() && file.Name() != "." {
		currDepth++
	}

	// fmt.Fprintf(w, "\n[dirTree] %v %v\n", path, currDepth)

	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Errorf("os.ReadDir err: %w", err)
	}
	if len(entries) == 0 {
		return nil
	}

	if !printFiles {
		entries = fileterOnlyDirs(entries)
	}

	lastElIdx := len(entries) - 1

	for idx, entr := range entries {
		isLastEl := idx == lastElIdx

		if entr.IsDir() {
			processDirEl(w, entr.Name(), prefix, isLastEl)
			newPrefix := prefix
			if !isLastEl {
				newPrefix += "│\t"
			} else {
				newPrefix += "\t"
			}
			dirTreeNew(w, filepath.Join(path, entr.Name()), printFiles, newPrefix)
		} else {
			fileInfo, _ := entr.Info()
			sizeStr := fmt.Sprintf("(%vb)", fileInfo.Size())
			if fileInfo.Size() == 0 {
				sizeStr = "(empty)"
			}
			processDirEl(w, entr.Name()+" "+sizeStr, prefix, isLastEl)
		}
	}
	return nil
}

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	rootPath = os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, rootPath, printFiles)
	if err != nil {
		panic(err.Error())
	}
}
