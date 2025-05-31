package bucket

import (
	"encoding/csv"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"time"
)

var (
	InvalidBucketLength = "Invalid bucket length"
	InvalidBucketName   = "Invalid bucket name"
	logger              = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

// Disallowed patterns (double dot or double dash)

func IsValidBucketName(bucket string) error {
	validBucketPattern := regexp.MustCompile(`^[a-z0-9]([a-z0-9\-\.]{1,61}[a-z0-9])?$`)
	disallowedPatterns := regexp.MustCompile(`(\.\.|--)`)
	// Length check
	if len(bucket) < 3 || len(bucket) > 63 {
		return errors.New(InvalidBucketLength)
	}

	// Only valid structure allowed
	if !validBucketPattern.MatchString(bucket) {
		return errors.New(InvalidBucketName)
	}

	// Reject if contains ".." or "--"
	if disallowedPatterns.MatchString(bucket) {
		return errors.New(InvalidBucketName)
	}

	// Reject if it looks like an IP address
	if net.ParseIP(bucket) != nil {
		return errors.New(InvalidBucketName)
	}

	return nil
}

func BucketExists(bucket, filePath string) (bool, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer file.Close()
	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		return false, err
	}

	// Assume first row is header, so start at i=1
	for i, record := range records {
		if i == 0 {
			continue // skip header row
		}
		fmt.Println(record[0])
		if len(record) > 0 && record[0] == bucket {
			return true, nil // bucket found
		}
	}
	return false, nil
}

func CreateBucket(w http.ResponseWriter, r *http.Request) {
	logger.Info("CreateBucket() function is operating at the current moment!")

	var bucket string = r.URL.Path[6:]
	var filePath string = "storage/buckets.csv"

	// Check for bucket uniqueness
	bucketExists, err := BucketExists(bucket, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if bucketExists {
		http.Error(w, "Buckets with similar names are not allowed!", http.StatusConflict)
		return
	}

	// Check for bucket validity
	err = IsValidBucketName(bucket)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Appending to csv file
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		http.Error(w, "Failed to open CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	csvWriter := csv.NewWriter(file)
	defer csvWriter.Flush()

	now := time.Now().Format(time.RFC3339)

	record := []string{
		bucket,   // Name
		now,      // CreationTime
		now,      // LastModifiedTime (same as creation for new)
		"active", // Status
	}

	err = csvWriter.Write(record)
	if err != nil {
		http.Error(w, "Failed to write to CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Creating actual bucket
	err = os.MkdirAll("storage/"+bucket, 0o755)
	if err != nil {
		http.Error(w, "Failed to create actual directory (bucket): "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Optional success message
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Bucket created successfully!"))
}
