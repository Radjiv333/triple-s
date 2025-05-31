package pkg

import (
	"errors"
	"log/slog"
	"os"
)

var (
	InvalidBucketLength = "Invalid bucket length"
	InvalidBucketName   = "Invalid bucket name"
	logger              = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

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
	if IsIpAddress(bucket) {
		return errors.New(InvalidBucketName)
	}
	return nil
}
