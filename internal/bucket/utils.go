package bucket

import (
	"encoding/csv"
	"os"
	"time"

	"triple-s/internal/utils"
)

func DeleteBucketFromCSV(filePath, bucketName string) error {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	var updatedRecords [][]string
	for _, record := range records {
		if record[0] != bucketName {
			updatedRecords = append(updatedRecords, record)
		}
	}

	// Rewind the file and truncate it
	file.Seek(0, 0)
	file.Truncate(0)

	writer := csv.NewWriter(file)
	err = writer.WriteAll(updatedRecords)
	if err != nil {
		return err
	}
	return nil
}

func UpdateBucketCSV(filePath, bucketName string) error {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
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
		return err
	}

	// Creating actual bucket
	err = os.MkdirAll(utils.BaseDir+bucketName, 0o755)
	return err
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

func CreateCSVInsideBucket(filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	record := []string{
		"ObjectKey",
		"Size",
		"ContentType",
		"LastModified",
	}

	err = writer.Write(record)
	return err
}

func IsEmptyBucket(bucketName string) (bool, error) {
	filePath := utils.BaseDir + bucketName + "/" + utils.ObjectsCSV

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
	if len(records) <= 1 {
		return true, nil
	}
	return false, nil
}
