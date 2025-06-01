package bucket

import (
	"encoding/csv"
	"net/http"
	"os"
)

func DeleteFromBucketsCSV(filePath string) error {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
}

func DeleteBucket(w http.ResponseWriter, r *http.Request) {
	logger.Info("DeleteBucket() function is operating at the current moment!")

	bucket := r.URL.Path[6:]

	filePath := "storage/buckets.csv"
	bucketExists, err := BucketExists(bucket, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Bucket does not exist!", http.StatusConflict)
		return
	}

	// Ensuring the bucket is empty

	// Ensuring the bucket is empty

	DeleteFromBucketsCSV(filePath)
}
