package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

func copyDirRecurse(from, to string) error {
	_, err := os.Stat(from)
	if err != nil {
		return err
	}
	err = os.MkdirAll(to, os.ModePerm)
	if err != nil {
		log.Printf("Error creating directory: %v", err)
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		sourcePath := filepath.Join(from, entry.Name())
		destPath := filepath.Join(to, entry.Name())

		if entry.IsDir() {
			err = copyDirRecurse(sourcePath, destPath)
			if err != nil {
				log.Printf("Error copying directory: %v", err)
			}
		} else {
			err = copyFile(sourcePath, destPath)
			if err != nil {
				log.Printf("Error copying file: %v", err)
			}
		}
	}
	return nil
}

func copyFile(sourceFile, destFile string) error {
	src, err := os.Open(sourceFile)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(destFile)
	if err != nil {
		return err
	}
	defer dst.Close()
	srcInfo, err := os.Stat(sourceFile)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	if err != nil {
		return err
	}

	err = os.Chmod(destFile, srcInfo.Mode())
	if err != nil {
		return err
	}
	return nil
}
