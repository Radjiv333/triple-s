package bucket

import (
	"encoding/csv"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"

	"triple-s/pkg"
)

var (
	InvalidBucketLength = "Invalid bucket length"
	InvalidBucketName   = "Invalid bucket name"
	logger              = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

// Disallowed patterns (double dot or double dash)

func isValidBucketName(bucket string) error {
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

func CreateBucket(w http.ResponseWriter, r *http.Request) {
	logger.Info("CreateBucket() function is operating at the current moment!")

	var bucket string = r.URL.Path[6:]
	err := isValidBucketName(bucket)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Checking for bucket uniqueness below

	// return error message 409 in case of duplication

	// Checking for bucket uniqueness above

	var filePath string = "storage/buckets.csv"
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	
}

func isValidBucketNameOld(bucket string) error {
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
