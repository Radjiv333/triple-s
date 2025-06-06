package object

import (
	"encoding/csv"
	"io"
	"os"
	"strconv"
	"time"

	"triple-s/internal/utils"
)

func UploadObjectToBucket(bucketName, objectName string, content io.Reader) error {
	filePath := utils.BaseDir + bucketName + "/" + objectName
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, content)
	return err
}

func UploadObjectToCSV(bucketName, objectName, contentType string, size int64) error {
	filePath := utils.BaseDir + bucketName + "/" + utils.ObjectsCSV
	var file *os.File
	var err error
	sizeStr := strconv.FormatInt(size, 10)
	now := time.Now().Format(time.RFC3339)
	objectExists, err := ObjectExists(bucketName, objectName)
	if err != nil {
		return err
	} else if objectExists {
		file, err = os.OpenFile(filePath, os.O_RDWR, 0o644)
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
			if record[0] == objectName {
				updatedRecord := []string{
					objectName, sizeStr, contentType, now,
				}
				updatedRecords = append(updatedRecords, updatedRecord)
			} else {
				updatedRecords = append(updatedRecords, record)
			}
		}

		file.Seek(0, 0)
		file.Truncate(0)

		writer := csv.NewWriter(file)
		err = writer.WriteAll(updatedRecords)
		writer.Flush()
		return err
	} else {
		file, err = os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		defer writer.Flush()

		record := []string{
			objectName,
			sizeStr,
			contentType,
			now,
		}

		err = writer.Write(record)
		return err
	}
}

func ObjectExists(bucketName, objectName string) (bool, error) {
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

	for i, record := range records {
		if i == 0 {
			continue
		}
		if record[0] == objectName {
			return true, nil
		}
	}
	return false, nil
}

func DeleteObjectFromBucketCSV(bucketName, objectName string) error {
	filePath := utils.BaseDir + bucketName + "/" + utils.ObjectsCSV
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
		if record[0] != objectName {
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
