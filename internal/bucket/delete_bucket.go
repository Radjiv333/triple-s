package bucket

import (
	"encoding/xml"
	"net/http"
	"os"

	"triple-s/internal/utils"
)

type XMLError struct {
	XMLName xml.Name `xml:"error"`
	Message string   `xml:"message"`
}

type XMLSuccess struct {
	XMLName xml.Name `xml:"success"`
	Message string   `xml:"message"`
}

func DeleteBucket(w http.ResponseWriter, r *http.Request) {
	utils.Logger.Info("DeleteBucket() function is operating at the current moment!")

	bucketName := r.URL.Path[1:]
	filePath := utils.BucketsCSVPath

	// Checking if bucket exists
	bucketExists, err := BucketExists(bucketName, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Bucket does not exist!", http.StatusNotFound)
		return
	}

	// Ensuring the bucket is empty
	isEmptyBucket, err := IsEmptyBucket(bucketName)
	if err != nil {
		http.Error(w, "Failed to see if bucket is empty: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !isEmptyBucket {
		http.Error(w, "Bucket cannot contain object during deletion!", http.StatusConflict)
		return
	}

	// Deleting bucket from buckets.csv file
	err = DeleteBucketFromCSV(filePath, bucketName)
	if err != nil {
		http.Error(w, "Failed to delete bucket from CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Deleting actual bucket from directory
	err = os.RemoveAll(utils.BaseDir + bucketName)
	if err != nil {
		http.Error(w, "Error deleting directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Success message
	w.Header().Set("Content-type", "text/plain")
	w.Write([]byte("Bucket successfully deleted!"))
}
