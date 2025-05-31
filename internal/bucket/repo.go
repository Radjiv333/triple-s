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

	"triple-s/pkg"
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
		http.Error(w, "Buckets with similar names are not allowed", http.StatusConflict)
		return
	}

	// Check for bucket validity
	err = IsValidBucketName(bucket)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Appending to file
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

	// Optional success message
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Bucket created successfully!"))
}

func IsValidBucketNameOld(bucket string) error {
	var isRepeatedHyphen bool = false
	var isRepeatedPeriod bool = false
	bucketLen := len(bucket)
	if bucketLen < 3 || bucketLen > 63 {
		return errors.New(InvalidBucketLength)
	}
	for i := 0; i < len(bucket); i++ {
		if !(bucket[i] == 45 || bucket[i] == 46 || (bucket[i] >= 48 && bucket[i] <= 57) || (bucket[i] >= 97 && bucket[i] <= 122)) {
			return errors.New(InvalidBucketName)
		}
		// Check for consecutive hypens and periods
		if bucket[i] == 45 {
			if isRepeatedHyphen {
				return errors.New(InvalidBucketName)
			}
			isRepeatedPeriod = false
			isRepeatedHyphen = true
		} else if bucket[i] == 46 {
			if isRepeatedPeriod {
				return errors.New(InvalidBucketName)
			}
			isRepeatedHyphen = false
			isRepeatedPeriod = true
		} else {
			isRepeatedHyphen = false
			isRepeatedPeriod = false
		}
	}
	if pkg.IsIpAddress(bucket) {
		return errors.New(InvalidBucketName)
	}
	return nil
}
