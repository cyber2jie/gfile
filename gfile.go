package main

import (
	"context"
	"io"
	"log"
	"os"
	"os/signal"
	"path"
	"regexp"
	"strings"
	"sync"
)

const copyDir = ".gfile/copy"

type gfileOperateDelete struct {
	backup bool
}

func (gfod *gfileOperateDelete) operate(file *gfile) {
	if gfod.backup {
		copyOperate := operates[operate_copy]
		copyOperate.operate(file)
	}
	p := path.Join(file.path, file.name)
	log.Printf("delete file %s", p)
	err := os.RemoveAll(p)
	if err != nil {
		log.Printf("delete file error, %v", err)
	}
}

type gfileOperateCopy struct{}

func sanitizeFilename(filename string) string {
	invalidChars := []string{"\\", "/", ":", "*", "?", "\"", "<", ">", "|"}
	sanitized := filename
	for _, char := range invalidChars {
		sanitized = strings.ReplaceAll(sanitized, char, "")
	}
	sanitized = strings.TrimSpace(sanitized)
	return sanitized
}
func (gfoc *gfileOperateCopy) operate(file *gfile) {
	p := path.Join(file.path, file.name)
	pathName := strings.ReplaceAll(file.path, "\\", "/")
	pathName = strings.Join(strings.Split(pathName, "/"), "_")
	pathName = sanitizeFilename(pathName) + "_" + file.name
	newPath := path.Join(copyDir, pathName)
	if file.isDir {
		copyDirRecurse(p, newPath)
	} else {
		w, err := os.Create(newPath)
		if err != nil {
			log.Printf("create file error, %v", err)
			return
		}
		defer w.Close()

		r, err := os.Open(p)
		if err != nil {
			log.Printf("open file error, %v", err)
			return
		}
		defer r.Close()
		_, err = io.Copy(w, r)
		if err != nil {
			log.Printf("copy file error, %v", err)
		}
	}
}

type gfileOperateList struct{}

func (gfol *gfileOperateList) operate(file *gfile) {
	d := file.modTime.Format("2006-01-02")
	log.Printf("%s [%s,%dkb]", path.Join(file.path, file.name), d, file.size/1024)
}

const (
	operate_delete = "delete"
	operate_copy   = "copy"
	operate_list   = "list"
)

var operates = map[string]gfileOperate{
	operate_delete: &gfileOperateDelete{backup: true},
	operate_copy:   &gfileOperateCopy{},
	operate_list:   &gfileOperateList{},
}

func operates_string(join string) string {
	opKeys := make([]string, 0, len(operates))
	for k := range operates {
		opKeys = append(opKeys, k)
	}
	return strings.Join(opKeys, join)
}

func run(gf gfileFlags) {

	ctx, complete := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal)
	signal.Notify(sigChan, os.Kill, os.Interrupt)
	go run0(gf, complete)
	select {
	case <-sigChan:
		log.Printf("force interrupted! ")
		break
	case <-ctx.Done():
		break
	}
}

func run0(gf gfileFlags, complete context.CancelFunc) {
	fileInfo, err := os.Stat(gf.dir)
	if err != nil {

		if os.IsNotExist(err) {
			log.Printf("error: %s is not exist", gf.dir)
		} else {
			log.Printf("error: %v", err)
		}
		complete()
		return
	}

	if !fileInfo.IsDir() {
		log.Printf("error: %s is not a directory", gf.dir)
		complete()
		return
	}

	operate := operates[gf.operate]

	if operate == nil {
		log.Printf("error: can not find operate %s ", gf.operate)
		complete()
		return
	}

	if _, err := os.Stat(copyDir); os.IsNotExist(err) {
		os.MkdirAll(copyDir, os.ModePerm)
	}

	if gf.operate == operate_delete {
		if !gf.safe {
			opDelete := operate.(*gfileOperateDelete)
			opDelete.backup = false
		}
	}

	regx, err := regexp.Compile(gf.match)

	if err != nil {
		log.Printf("regex compile error, %v", err)
		complete()
		return
	}

	files, err := os.ReadDir(gf.dir)

	if err != nil {
		log.Printf("read dir error, %v", err)
		complete()
		return
	}

	waitGroup := sync.WaitGroup{}
	waitGroup.Add(2)

	//product match file,consume file
	gfileQueue := make(chan *gfile, 16)
	allProducted := make(chan struct{})
	go func() {
		defer waitGroup.Done()
		p := strings.ReplaceAll(gf.dir, "\\", "/")
		for _, file := range files {
			if regx.MatchString(file.Name()) {
				fileInfo, err := file.Info()
				if err != nil {
					log.Printf("get fileInfo error, %v", err)
					continue
				}
				gfileQueue <- &gfile{
					isDir:   file.IsDir(),
					modTime: fileInfo.ModTime(),
					name:    file.Name(),
					path:    p,
					size:    fileInfo.Size(),
				}
			} else if file.IsDir() {
				recurseMatch(p, file.Name(), regx, gfileQueue)
			}
		}
		allProducted <- struct{}{}
		close(gfileQueue)

	}()

	go func() {
		defer waitGroup.Done()
		for {
			select {
			case <-allProducted:
				for f := range gfileQueue {
					operate.operate(f)
				}

				return
			case f := <-gfileQueue:
				operate.operate(f)
			}
		}
	}()
	waitGroup.Wait()
	complete()
}
func recurseMatch(parent, dir string, regx *regexp.Regexp, gfileQueue chan *gfile) {
	p := path.Join(parent, dir)
	if _, err := os.Stat(p); err == nil {
		files, err := os.ReadDir(p)
		if err != nil {
			log.Printf("read dir error, %v", err)
			return
		}
		for _, file := range files {
			if regx.MatchString(file.Name()) {
				fileInfo, err := file.Info()
				if err != nil {
					log.Printf("get fileInfo error, %v", err)
					continue
				}
				gfileQueue <- &gfile{
					isDir:   file.IsDir(),
					modTime: fileInfo.ModTime(),
					name:    file.Name(),
					path:    p,
					size:    fileInfo.Size(),
				}
			} else if file.IsDir() {
				recurseMatch(p, file.Name(), regx, gfileQueue)
			}
		}
	}

}
