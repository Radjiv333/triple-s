package object

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"triple-s/internal/bucket"
	"triple-s/internal/utils"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

func UploadObjectToBucket(bucketName, objectName string, content io.Reader) error {
	filePath := utils.Base + bucketName + "/" + objectName
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, content)
	return err
}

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
		http.Error(w, "URL Path is incorrect! No sufficient arguments", http.StatusExpectationFailed)
		return
	}

	// Validating the bucket
	bucketExists, err := bucket.BucketExists(bucketName, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Such bucket does not exist!", http.StatusConflict)
		return
	}

	// Validating the object
	if objectName != "" {
		logger.Info("Object is fine!")
	}

	// Saving object to a bucket

	err = UploadObjectToBucket(bucketName, objectName, r.Body)
	fmt.Println(utils.Base + bucketName)
	if err != nil {
		http.Error(w, "Failed to Upload object to the actual bucket (directory): "+err.Error(), http.StatusConflict)
		return
	}
}

