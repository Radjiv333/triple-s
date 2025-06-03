package object

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"triple-s/internal/bucket"
)

var (
	logger = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

func UploadObject(w http.ResponseWriter, r *http.Request) {
	logger.Info("UploadObject() function is operating at the current moment!")

	paths := strings.Split(r.URL.Path, "/")
	var object string
	var bucketName string
	filePath := "storage/buckets.csv"
	if len(paths) >= 4 {
		bucketName = paths[2]
		object = paths[3]
	}

	// Veryfying the bucket
	bucketExists, err := bucket.BucketExists(bucketName, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Such bucket does not exist!", http.StatusConflict)
		return
	}

	// Validating the object
	if object != "" {
		logger.Info("Object is fine!")
	} 
	
}
