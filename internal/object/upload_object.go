package object

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"triple-s/internal/bucket"
	"triple-s/internal/utils"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

func UploadObject(w http.ResponseWriter, r *http.Request) {
	logger.Info("UploadObject() function is operating at the current moment!")

	paths := strings.Split(r.URL.Path, "/")
	var objectName string
	var bucketName string

	filePath := utils.Storage
	if len(paths) == 4 {
		bucketName = paths[2]
		objectName = paths[3]
	} else {
		http.Error(w, "URL Path is incorrect! No sufficient arguments.", http.StatusExpectationFailed)
		return
	}

	// Validating the bucket
	bucketExists, err := bucket.BucketExists(bucketName, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Such bucket does not exist!", http.StatusBadRequest)
		return
	}

	// Validating the object
	err = bucket.IsValidBucketName(objectName)
	if err != nil {
		http.Error(w, "Failed to validate the object name: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Saving object to a bucket
	err = UploadObjectToBucket(bucketName, objectName, r.Body)
	if err != nil {
		http.Error(w, "Failed to Upload object to the actual bucket (directory): "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Saving to bucket CSV file
	err = UploadObjectToCSV(bucketName, objectName, r.Header.Get("Content-Type"), r.ContentLength)
	if err != nil {
		http.Error(w, "Failed to Upload object to CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "text/plain")
	w.Write([]byte("Object successfully uploaded!"))
}
