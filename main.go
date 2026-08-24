package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	fmt.Printf("Duplicate Finder: scanning %s\n", dir)
	hashes := map[string][]string{}
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || info.Size() > 1000000 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		sum := fmt.Sprintf("%x", sha256.Sum256(data))
		hashes[sum] = append(hashes[sum], path)
		return nil
	})
	dupes := 0
	for sum, files := range hashes {
		if len(files) > 1 {
			dupes++
			fmt.Printf("  DUPE [%s...]:\n", sum[:8])
			for _, f := range files {
				fmt.Printf("    - %s\n", f)
			}
		}
	}
	fmt.Printf("\nFound %d duplicate groups\n", dupes)
}