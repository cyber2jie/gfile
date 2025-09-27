package main

import (
	"fmt"
	"time"
)

type gfileFlags struct {
	dir     string
	match   string
	operate string
	safe    bool
}

func (fg gfileFlags) String() string {
	return fg.dir + "," + fg.match + "," + fg.operate + "," + fmt.Sprintf("%v", fg.safe)
}

type gfile struct {
	name    string
	path    string
	size    int64
	modTime time.Time
	isDir   bool
}

type gfileOperate interface {
	operate(file *gfile)
}
