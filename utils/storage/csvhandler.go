package storage

import (
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"honnef.co/go/tools/config"
)

type Bucket struct {
	Name             string    `xml:"Name"`
	CreationTime     time.Time `xml:"CreationTime"`
	LastModifiedTime time.Time `xml:"LastModifiedTime"`
	Status           string    `xml:"Status"`
}

type XMLErrorResponse struct {
	XMLName xml.Name `xml:"Error"`
	Message string   `xml:"Message"`
	Code    int      `xml:"Code"`
}

func DataHandler() {
	if _, err := os.Stat(*config.Dir); os.IsNotExist(err) {
		if err := os.MkdirAll(*config.Dir, os.ModePerm); err != nil {
			log.Fatalf("Error creating directory: %v", err)
		}
	}
	// Create buckets.csv to store bucket metadata if it doesn't exist
	bucketFile := filepath.Join(*config.Dir, "buckets.csv")
	if _, err := os.Stat(bucketFile); os.IsNotExist(err) {
		file, err := os.Create(bucketFile)
		if err != nil {
			log.Fatalf("Error creating buckets.csv: %v", err)
		}
		defer file.Close()
		writer := csv.NewWriter(file)
		writer.Write([]string{"Name", "CreationTime", "LastModifiedTime", "Status"}) // Header
		writer.Flush()
	}
}

func ReadBuckets(filePath string) ([]Bucket, error) {
	var buckets []Bucket

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	for _, record := range records[1:] {
		creationTime, _ := time.Parse(time.DateTime, record[1])
		lastModifiedTime, _ := time.Parse(time.DateTime, record[2])

		bucket := Bucket{
			Name:             record[0],
			CreationTime:     creationTime,
			LastModifiedTime: lastModifiedTime,
			Status:           record[3],
		}
		buckets = append(buckets, bucket)
	}

	return buckets, nil
}

func PutInfoCSV(bucket *Bucket, w http.ResponseWriter) error {
	file, err := os.OpenFile(*config.Dir+"/"+"buckets.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		WriteXMLError(w, "Failed to open CSV file", http.StatusInternalServerError)
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	record := []string{
		bucket.Name,
		bucket.CreationTime.Format("2006-01-02 15:04:05"),
		bucket.LastModifiedTime.Format("2006-01-02 15:04:05"),
		bucket.Status,
	}
	fmt.Println("record: ", record)

	err = writer.Write(record)
	if err != nil {
		WriteXMLError(w, "Failed to write to CSV file", http.StatusInternalServerError)
		return err
	}
	return nil
}

func UpdateBucketMetadata(bucket *Bucket, bucketName string) error {
	metaFilePath := filepath.Join(*config.Dir, "buckets.csv")
	log.Println(metaFilePath)
	metaFile, err := os.OpenFile(metaFilePath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	defer metaFile.Close()

	reader := csv.NewReader(metaFile)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	bucketIndex := slices.IndexFunc(records, func(record []string) bool {
		return record[0] == bucketName
	})

	files, err := os.ReadDir(*config.Dir + "/" + bucketName)
	if err != nil {
		return err
	}

	if len(files) >= 1 && files[0].Name() != "objects.csv" {
		bucket.Status = "Active"
	} else {
		bucket.Status = "Marked for deletion"
	}

	if bucketIndex != -1 {
		records[bucketIndex][1] = bucket.CreationTime.Format(time.RFC3339)
		records[bucketIndex][2] = bucket.LastModifiedTime.Format(time.RFC3339)
		records[bucketIndex][3] = bucket.Status
	}

	metaFile, err = os.OpenFile(metaFilePath, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer metaFile.Close()

	writer := csv.NewWriter(metaFile)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return err
	}

	log.Printf("Bucket '%s' metadata updated successfully", bucket.Name)
	return nil
}

func WriteXMLError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(code)

	xmlResponse := XMLErrorResponse{
		Message: message,
		Code:    code,
	}

	xmlData, err := xml.MarshalIndent(xmlResponse, "", "  ")
	if err != nil {
		log.Printf("Error generating XML response: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Write(xmlData)
}

func IsBucketEmpty(bucketName string) (bool, error) {
	bucketPath := filepath.Join(*config.Dir, bucketName)

	dir, err := os.Open(bucketPath)
	if err != nil {
		return false, err
	}
	defer dir.Close()

	files, err := dir.Readdirnames(0)
	if err != nil {
		return false, err
	}

	for _, file := range files {
		if file != "objects.csv" {
			return false, nil
		}
	}

	return true, nil
}
