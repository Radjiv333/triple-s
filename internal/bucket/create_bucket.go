package bucket

import (
	"encoding/csv"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"time"

	"triple-s/internal/utils"
)

var (
	InvalidBucketLength = "Invalid bucket length"
	InvalidBucketName   = "Invalid bucket name"
	logger              = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

func CreateBucket(w http.ResponseWriter, r *http.Request) {
	logger.Info("CreateBucket() function is operating at the current moment!")

	var bucketName string = r.URL.Path[6:]
	var filePath string = utils.Storage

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
	err = IsValidBucketName(bucketName)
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
		bucketName, // Name
		now,        // CreationTime
		now,        // LastModifiedTime (same as creation for new)
		"active",   // Status
	}

	err = csvWriter.Write(record)
	if err != nil {
		http.Error(w, "Failed to write to CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Creating actual bucket
	err = os.MkdirAll(utils.Base+bucketName, 0o755)
	if err != nil {
		http.Error(w, "Failed to create actual directory (bucket): "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Optional success message
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Bucket created successfully!"))
}

func IsValidBucketName(bucketName string) error {
	// Disallowed patterns (double dot or double dash)
	validBucketPattern := regexp.MustCompile(`^[a-z0-9]([a-z0-9\-\.]{1,61}[a-z0-9])?$`)
	disallowedPatterns := regexp.MustCompile(`(\.\.|--)`)
	// Length check
	if len(bucketName) < 3 || len(bucketName) > 63 {
		return errors.New(InvalidBucketLength)
	}

	// Only valid structure allowed
	if !validBucketPattern.MatchString(bucketName) {
		return errors.New(InvalidBucketName)
	}

	// Reject if contains ".." or "--"
	if disallowedPatterns.MatchString(bucketName) {
		return errors.New(InvalidBucketName)
	}

	// Reject if it looks like an IP address
	if net.ParseIP(bucketName) != nil {
		return errors.New(InvalidBucketName)
	}

	return nil
}

func BucketExists(bucketName, filePath string) (bool, error) {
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
		if len(record) > 0 && record[0] == bucketName {
			return true, nil // bucket found
		}
	}
	return false, nil
}
