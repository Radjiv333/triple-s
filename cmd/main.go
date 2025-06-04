package main

import (
	"encoding/csv"
	"log"
	"log/slog"
	"net/http"
	"os"

	"triple-s/internal/bucket"
	"triple-s/internal/object"
	"triple-s/internal/utils"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

func CreateInitialBucketsCSV(filePath string) error {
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

	logger.Info("buckets.csv file successfully created!")
	return nil
}

func main() {
	filePath := utils.Storage
	err := CreateInitialBucketsCSV(filePath)
	if err != nil {
		log.Fatal("Failed to initialize buckets.csv: " + err.Error())
	}

	// Buckets
	http.HandleFunc("PUT /data/{BucketName}", bucket.CreateBucket)
	http.HandleFunc("GET /data/", bucket.GetBuckets)
	http.HandleFunc("DELETE /data/{BucketName}", bucket.DeleteBucket)

	// Objects
	http.HandleFunc("PUT /data/{BucketName}/{ObjectKey}", object.UploadObject)
	http.HandleFunc("GET /data/{BucketName}/{ObjectKey}", object.GetObject)
	http.HandleFunc("DELETE /data/{BucketName}/{ObjectKey}", object.DeleteObject)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
