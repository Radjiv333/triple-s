package bucket

import (
	"net/http"

	"triple-s/internal/utils"
)

func CreateBucket(w http.ResponseWriter, r *http.Request) {
	utils.Logger.Info("CreateBucket() function is operating at the current moment!")

	var bucketName string = r.URL.Path[1:]
	var filePath string = utils.BucketsCSVPath

	// Check for bucket uniqueness
	bucketExists, err := BucketExists(bucketName, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if bucketExists {
		http.Error(w, "Buckets with similar names are not allowed!", http.StatusConflict)
		return
	}

	// Check for bucket validity
	err = utils.ValidateName(utils.ResourceBucket, bucketName)
	if err != nil {
		http.Error(w, "Failed to validate bucket: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Appending to csv file
	err = UpdateBucketCSV(filePath, bucketName)
	if err != nil {
		http.Error(w, "Failed to update CSV: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = CreateCSVInsideBucket(utils.BaseDir + bucketName + "/" + utils.ObjectsCSV)
	if err != nil {
		http.Error(w, "Failed to create CSV inside the bucket: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-type", "text/plain")
	w.Write([]byte("Bucket successfully created!"))
}
