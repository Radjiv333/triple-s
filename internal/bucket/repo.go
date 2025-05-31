package bucket

import (
	"errors"
	"net"
	"net/http"
	"os"
	"regexp"
	"triple-s/pkg"
)

var (
	InvalidBucketLength = "Invalid bucket length"
	InvalidBucketName   = "Invalid bucket name"
)

// Disallowed patterns (double dot or double dash)

func isValidBucketName(bucket string) error {
	var validBucketPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9\-\.]{1,61}[a-z0-9])?$`)
	var disallowedPatterns = regexp.MustCompile(`(\.\.|--)`)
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

func CreateBucket(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprint(w, "Created bucket!")
	var bucket string = r.URL.Path[6:]
	err := isValidBucketName(bucket)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	// Checking for bucket uniquness below

	// return error message 409 in case of duplication

	// Checking for bucket uniquness above

	var filePath string = "triple-s/storage/bucket.csv"
	file, err := os.Open(filePath)
	defer file.Close()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
}
