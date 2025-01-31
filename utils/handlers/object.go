package handlers

import (
	"encoding/csv"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"
	config "triple-s/terminal"
	"triple-s/utils/storage"
)

var m2 = map[string]func(http.ResponseWriter, *http.Request){
	http.MethodPut:    PutObjectHandler,
	http.MethodDelete: DeleteObjectHandler,
	http.MethodGet:    GetObjectHandler,
}

func ObjectHandler(w http.ResponseWriter, r *http.Request) {
	if method, ok := m2[r.Method]; ok {
		method(w, r)
		return
	}
	log.Printf("Method not allowed")
	storage.WriteXMLError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func PutObjectHandler(w http.ResponseWriter, r *http.Request) {
	bucketName := r.PathValue("bucket")
	objectKey := r.PathValue("object")
	// Validate the bucket exists
	bucketPath := *config.Dir + "/" + bucketName
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		storage.WriteXMLError(w, "Bucket does not exist", http.StatusNotFound)
		return
	}
	// Validate the object key (you can expand the validation if needed)
	validObjectKey := regexp.MustCompile(`^[a-zA-Z0-9_\-\.]+$`).MatchString
	if !validObjectKey(objectKey) {
		storage.WriteXMLError(w, "Invalid object key", http.StatusBadRequest)
		return
	}
	// Save the file
	filePath := bucketPath + "/" + objectKey
	file, err := os.Create(filePath)
	if err != nil {
		storage.WriteXMLError(w, "Failed to save the object", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	// Write binary content
	_, err = io.Copy(file, r.Body)
	if err != nil {
		storage.WriteXMLError(w, "Failed to write object data", http.StatusInternalServerError)
		return
	}
	// Get file size and content-type
	fileInfo, _ := file.Stat()
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	// Update the CSV metadata file
	bucket := &storage.Bucket{
		Name:             bucketName,
		CreationTime:     time.Now(),
		LastModifiedTime: time.Now(),
		Status:           "Marked for deletion", // Определение статуса
	}
	err = storage.UpdateBucketMetadata(bucket, bucketName)
	if err != nil {
		storage.WriteXMLError(w, "Failed to update bucket metadata", http.StatusInternalServerError)
		return
	}
	updateObjectMetadata(bucketPath, objectKey, fileInfo.Size(), contentType)
	// Respond with success
	w.WriteHeader(http.StatusOK)
}

func updateObjectMetadata(bucketPath, objectKey string, size int64, contentType string) {
	csvPath := bucketPath + "/objects.csv"
	file, err := os.OpenFile(csvPath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		log.Printf("Failed to open CSV file: %v", err)
		return
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Printf("Failed to read CSV file: %v", err)
		return
	}
	objectIndex := -1
	for i, record := range records {
		if len(record) > 0 && record[0] == objectKey { // Ищем по ключу объекта
			objectIndex = i
			break
		}
	}
	if objectIndex != -1 {
		records[objectIndex] = []string{
			objectKey,
			strconv.FormatInt(size, 10),
			contentType,
			time.Now().Format(time.RFC3339),
		}
	} else {
		newRecord := []string{
			objectKey,
			strconv.FormatInt(size, 10),
			contentType,
			time.Now().Format(time.RFC3339),
		}
		records = append(records, newRecord)
	}
	if err := file.Truncate(0); err != nil {
		log.Printf("Failed to truncate CSV file: %v", err)
		return
	}
	if _, err := file.Seek(0, 0); err != nil {
		log.Printf("Failed to seek to start of file: %v", err)
		return
	}
	writer := csv.NewWriter(file)
	defer writer.Flush()
	if err := writer.WriteAll(records); err != nil {
		log.Printf("Failed to write updated records to CSV: %v", err)
		return
	}
	log.Printf("Object '%s' metadata updated successfully", objectKey)
}

func GetObjectHandler(w http.ResponseWriter, r *http.Request) {
	bucketName := r.PathValue("bucket")
	objectKey := r.PathValue("object")
	bucketPath := *config.Dir + "/" + bucketName
	filePath := bucketPath + "/" + objectKey
	// Check if object exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		storage.WriteXMLError(w, "Object not found", http.StatusNotFound)
		return
	}
	// create file and send content
	file, err := os.ReadFile(filePath)
	if err != nil {
		log.Println("error")
		return
	}
	w.Write(file)
}

func DeleteObjectHandler(w http.ResponseWriter, r *http.Request) {
	bucketName := r.PathValue("bucket")
	objectKey := r.PathValue("object")
	bucketPath := *config.Dir + "/" + bucketName
	filePath := bucketPath + "/" + objectKey
	// Check if object exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		storage.WriteXMLError(w, "Object not found", http.StatusNotFound)
		return
	}
	// Delete the object
	err := os.Remove(filePath)
	if err != nil {
		storage.WriteXMLError(w, "Failed to delete object", http.StatusInternalServerError)
		return
	}
	// Update the CSV file by removing the object entry
	store := &storage.Bucket{}
	storage.UpdateBucketMetadata(store, bucketName)
	removeObjectFromMetadata(bucketPath, objectKey)
	w.WriteHeader(http.StatusNoContent)
}

func removeObjectFromMetadata(bucketPath, objectKey string) {
	csvPath := bucketPath + "/objects.csv"
	file, err := os.Open(csvPath)
	if err != nil {
		log.Printf("Failed to open metadata: %v", err)
		return
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		log.Printf("Failed to read metadata: %v", err)
		return
	}

	// Remove the entry for the deleted object
	updatedRecords := [][]string{}
	for _, record := range records {
		if record[0] != objectKey {
			updatedRecords = append(updatedRecords, record)
		}
	}
	// Write the updated records back to the file
	file, err = os.Create(csvPath)
	if err != nil {
		log.Printf("Failed to update metadata: %v", err)
		return
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	writer.WriteAll(updatedRecords)
	writer.Flush()
}
