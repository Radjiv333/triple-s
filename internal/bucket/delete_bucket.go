package bucket

import (
	"encoding/csv"
	"encoding/xml"
	"net/http"
	"os"
)

func DeleteBucketFromCSV(filePath, bucket string) error {
	logger.Info("Deleting bucket from csv...")
	file, err := os.OpenFile(filePath, os.O_RDWR, 0644)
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
		if record[0] != bucket {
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

func DeleteBucket(w http.ResponseWriter, r *http.Request) {
	logger.Info("DeleteBucket() function is operating at the current moment!")

	bucket := r.URL.Path[6:]

	filePath := "storage/buckets.csv"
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
	}

	// Ensuring the bucket is empty

	// Ensuring the bucket is empty

	err = DeleteBucketFromCSV(filePath, bucket)
	if err != nil {
		http.Error(w, "Failed to delete bucket from CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
