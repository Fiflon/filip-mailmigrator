package models

import "time"

type Email struct {
	UID       uint32
	MessageID string
	Subject   string
	From      string
	To        []string
	Date      time.Time
	Body      []byte
	Flags     []string
	Folder    string
}

type Folder struct {
	Name       string
	Delimiter  string
	Attributes []string
}

type MigrationResult struct {
	UID     uint32
	Success bool
	Error   error
}
