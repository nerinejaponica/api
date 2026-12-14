package upload

import "time"

// LIMITS OF THE UPLOAD ENDPOINT, MaxSize IS BELOW THE 4.5 MB REQUEST LIMIT OF VERCEL ONLY BECAUSE THE FILE GOES STRAIGHT TO R2
const (
	MaxSize = 5 << 20
	URLTTL  = 5 * time.Minute

	methodPut = "PUT"
	idBytes   = 16
)

// fileExtensions MAPS EACH ALLOWED CONTENT TYPE TO THE EXTENSION OF THE KEY
var fileExtensions = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
}

// folders MAPS EACH KIND OF CONTENT TO ITS FOLDER IN THE BUCKET
var folders = map[string]string{
	"song":       "songs",
	"literature": "literature",
	"post":       "posts",
}
