package main

import (
	"io"
)

type FileSystemPlayerStore struct {
	database io.ReadSeeker
}

func (fs *FileSystemPlayerStore) GetLeague() []Player {
	fs.database.Seek(0, io.SeekStart)
	league, _ := NewLeague(fs.database)
	return league
}
