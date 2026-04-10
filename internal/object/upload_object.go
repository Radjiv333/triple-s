package object

import (
	"net/http"
	"strings"

	"triple-s/internal/bucket"
	"triple-s/internal/utils"
)

func UploadObject(w http.ResponseWriter, r *http.Request) {
	utils.Logger.Info("UploadObject() function is operating at the current moment!")

	paths := strings.Split(r.URL.Path, "/")
	var objectName string
	var bucketName string

	filePath := utils.BucketsCSVPath
	if len(paths) == 3 {
		bucketName = paths[1]
		objectName = paths[2]
	} else {
		http.Error(w, "URL Path is incorrect! No sufficient arguments.", http.StatusExpectationFailed)
		return
	}

	// Validating the bucket
	bucketExists, err := bucket.BucketExists(bucketName, filePath)
	if err != nil {
		utils.Logger.Error("Found identical buckets", "error", err.Error())
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		utils.Logger.Error("Bucket does not exist")
		http.Error(w, "Such bucket does not exist!", http.StatusBadRequest)
		return
	}

	// Validating the object
	err = utils.ValidateName(utils.ResourceBucket, objectName)
	if err != nil {
		utils.Logger.Error("Failed to validate the object name", "error", err.Error())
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
