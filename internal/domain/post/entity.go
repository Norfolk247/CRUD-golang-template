package post

import "time"

type RawPost struct {
	id           int64
	date_created time.Time
	content      string
	author_id    int64
}

type Post struct {
	ID          int64
	DateCreated time.Time
	Content     string
	Author      string
}
