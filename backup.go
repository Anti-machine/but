package main

type backup struct {
	name string
	path string // full path
	size int64  // kilobytes
}

var backups []backup
