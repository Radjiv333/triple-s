package object

import (
	"net/http"
	"os"
	"strings"

	"triple-s/internal/bucket"
	"triple-s/internal/utils"
)

func DeleteObject(w http.ResponseWriter, r *http.Request) {
	utils.Logger.Info("DeleteObject() function is operating at the current moment!")
	directories := strings.Split(r.URL.Path, "/")
	var bucketName string
	var objectName string

	if len(directories) == 3 {
		bucketName = directories[1]
		objectName = directories[2]
	}

	bucketExists, err := bucket.BucketExists(bucketName, utils.BucketsCSVPath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Bucket does not exist!", http.StatusBadRequest)
		return
	}

	objectExists, err := ObjectExists(bucketName, objectName)
	if err != nil {
		http.Error(w, "Checking for object uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !objectExists {
		http.Error(w, "Object does not exist!", http.StatusBadRequest)
		return
	}

	// Deleting object from actual bucket (directory)
	err = os.Remove(utils.BaseDir + bucketName + "/" + objectName)
	if err != nil {
		http.Error(w, "Failed to delete file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = DeleteObjectFromBucketCSV(bucketName, objectName)
	if err != nil {
		http.Error(w, "Failed to delete object from CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "text/plain")
	w.Write([]byte("Object successfully deleted!"))
}
