package bucket

import (
	"encoding/csv"
	"encoding/xml"
	"net/http"
	"os"

	"triple-s/internal/utils"
)

func DeleteBucketFromCSV(filePath, bucketName string) error {
	logger.Info("Deleting bucket from csv...")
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

type XMLError struct {
	XMLName xml.Name `xml:"error"`
	Message string   `xml:"message"`
}

type XMLSuccess struct {
	XMLName xml.Name `xml:"success"`
	Message string   `xml:"message"`
}

func DeleteBucket(w http.ResponseWriter, r *http.Request) {
	logger.Info("DeleteBucket() function is operating at the current moment!")

	bucket := r.URL.Path[6:]
	filePath := utils.Storage

	// Checking if bucket exists
	bucketExists, err := BucketExists(bucket, filePath)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		xmlError := XMLError{
			Message: "Bucket does not exist!",
		}
		xmlData, err := xml.Marshal(xmlError)
		if err != nil {
			http.Error(w, "Failed to encode XML: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusNotFound)
		w.Write(xmlData)
		return
	}

	// Ensuring the bucket is empty

	// Ensuring the bucket is empty

	// Deleting bucket from buckets.csv file
	err = DeleteBucketFromCSV(filePath, bucket)
	if err != nil {
		http.Error(w, "Failed to delete bucket from CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Deleting actual bucket from directory
	err = os.RemoveAll(utils.Base + bucket)
	if err != nil {
		http.Error(w, "Error deleting directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Success message
	xmlSuccess := XMLSuccess{
		Message: "Bucket successfully deleted!",
	}
	xmlData, err := xml.Marshal(xmlSuccess)
	if err != nil {
		http.Error(w, "Failed to marshalize xml struct to data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	w.Write(xmlData)
}
