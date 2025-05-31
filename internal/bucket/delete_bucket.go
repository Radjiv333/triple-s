package bucket

import (
	"net/http"
)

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

}
