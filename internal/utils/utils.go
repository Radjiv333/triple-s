package utils

import (
	"encoding/csv"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"unicode/utf8"
)

var (
	BaseDir        = "data/"
	BucketsCSV     = "buckets.csv"
	BucketsCSVPath = BaseDir + BucketsCSV
	ObjectsCSV     = "objects.csv"
	Logger         = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

const (
	InvalidLength               = "invalid length"
	InvalidName                 = "invalid name"
	ContainsDoubleDashDot       = "contains double dash or double dot"
	ContainsIP                  = "must not be formatted as an IP address"
	EmptyObjectName             = "object name must not be empty"
	InvalidObjectName           = "invalid object name"
	InvalidFirstOrLastCharacter = "invalid first or last character of the name: must be lowercase letter or digit"
	InvalidUTF                  = "contains invalid utf-8"
	AllowedCharacters           = "name allows to contain the following: lowercase letters, digits, dot, dash"
)

func CreateInitialBucketsCSV(filePath string) error {
	// VERY DANGEROUS: removes all the existing data in BaseDir folder before initialization
	if err := os.RemoveAll(BaseDir); err != nil {
		return err
	}

	err := os.MkdirAll(BaseDir, 0o755)
	if err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write CSV header
	header := []string{"Name", "CreationTime", "LastModifiedTime", "Status"}
	if err := writer.Write(header); err != nil {
		return err
	}

	Logger.Info("buckets.csv file successfully created!")
	return nil
}

type ResourceKind string

const (
	ResourceBucket ResourceKind = "bucket"
	ResourceObject ResourceKind = "object"
)

// ValidateName routes validation based on what is being validated.
func ValidateName(kind ResourceKind, name string) error {
	switch kind {
	case ResourceBucket:
		return ValidateBucketName(name)
	case ResourceObject:
		return ValidateObjectName(name)
	default:
		return errors.New("unknown resource kind")
	}
}

func ValidateBucketName(bucketName string) error {
	length := len(bucketName)

	// Your current rule allows 1..63.
	// AWS bucket naming is usually 3..63, but keeping your original behavior here.
	if length < 1 || length > 63 {
		return errors.New(InvalidLength)
	}

	// First and last character must be lowercase letter or digit.
	if !isLowerLetterOrDigit(bucketName[0]) || !isLowerLetterOrDigit(bucketName[length-1]) {
		return errors.New(InvalidFirstOrLastCharacter)
	}

	for i := 0; i < length; i++ {
		c := bucketName[i]

		// Allowed chars: lowercase letters, digits, dot, dash
		if !isLowerLetterOrDigit(c) && c != '.' && c != '-' {
			return errors.New(AllowedCharacters)
		}

		// Reject ".."
		if i > 0 && c == '.' && bucketName[i-1] == '.' {
			return errors.New(ContainsDoubleDashDot)
		}

		// Reject "--"
		if i > 0 && c == '-' && bucketName[i-1] == '-' {
			return errors.New(ContainsDoubleDashDot)
		}
	}

	// Reject names that look like an IP address.
	if net.ParseIP(bucketName) != nil {
		return errors.New(ContainsIP)
	}

	return nil
}

func ValidateObjectName(objectName string) error {
	// S3 object keys can be much more flexible than bucket names.
	// Common minimum rule: not empty.
	if objectName == "" {
		return errors.New(EmptyObjectName)
	}

	// Optional sanity checks that are often useful in practice:

	// Reject invalid UTF-8 if your system expects valid text keys.
	if !utf8.ValidString(objectName) {
		return errors.New(InvalidUTF)
	}

	// Avoid pure whitespace names if you do not want them in your system.
	if strings.TrimSpace(objectName) == "" {
		return errors.New(InvalidObjectName)
	}

	// Disallow null byte.
	for i := 0; i < len(objectName); i++ {
		if objectName[i] == 0 {
			return errors.New(InvalidObjectName)
		}
	}

	// If you want to forbid directory traversal style keys in your app layer,
	// uncomment this block. S3 itself allows many such names, but your app may not.
	//
	// if strings.Contains(objectName, "..") {
	// 	return errors.New(InvalidObjectName)
	// }

	return nil
}

func isLowerLetterOrDigit(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func Help() {
	fmt.Println("Simple Storage Service.\n\n**Usage:**\n    triple-s [-port <N>] [-dir <S>]\n    triple-s --help\n\n**Options:**\n- --help     Show this screen.\n- --port N   Port number\n- --dir S    Path to the directory")
}
