package handlers

// encoding/csv — 				для работы с CSV файлами.
// io —        					для работы с вводом/выводом данных (например, для записи в файл).
// log — 						для логирования ошибок и информационных сообщений.
// net/http — 					для работы с HTTP запросами и ответами.
// os — 						для работы с операционной системой, например, для работы с файлами и директориями.
// regexp — 					для работы с регулярными выражениями.
// strconv — 					для преобразования данных, например, для преобразования чисел в строки.
// time — 						для работы с временем.
// triple-s/config — 			импорт вашего конфигурационного пакета.
// triple-s/internal/storage — 	импорт пакета для работы с данными и метаданными.
import (
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
	"triple-s/utils/storage"

	config "triple-s/terminal"
)

var m = map[string]func(http.ResponseWriter, *http.Request){
	http.MethodPut:    PutBucketHandler,
	http.MethodDelete: DeleteBucketHandler,
}

func ErrHandling(bucketName string) (int, error) {
	if len(bucketName) < 3 || len(bucketName) > 63 {
		return http.StatusBadRequest, errors.New("bucket name must be between 3 and 63 characters")
	}

	validRegex := regexp.MustCompile(`^[a-z0-9.][a-z0-9\-\.]{1,61}[a-z0-9.]$`)
	if !validRegex.MatchString(bucketName) {
		return http.StatusBadRequest, errors.New("bucket name is invalid: only lowercase letters, numbers, hyphens (-), and dots (.) are allowed")
	}
	if strings.Contains(bucketName, "..") || strings.Contains(bucketName, "--") {
		return http.StatusBadRequest, errors.New("bucket name is invalid: only lowercase letters, numbers, hyphens (-), and dots (.) are allowed")
	}
	if net.ParseIP(bucketName) != nil {
		return http.StatusBadRequest, errors.New("bucket name must not be formatted as an IP address")
	}
	return 0, nil
}

func BucketHandler(w http.ResponseWriter, r *http.Request) {
	if method, ok := m[r.Method]; ok {
		storage.DataHandler()
		method(w, r)
		return
	}
	log.Printf("Method not allowed")
	storage.WriteXMLError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func PutBucketHandler(w http.ResponseWriter, r *http.Request) {
	bucketName := r.PathValue("bucket")

	statusCode, err := ErrHandling(bucketName)
	if err != nil {
		storage.WriteXMLError(w, err.Error(), statusCode)
		return
	}

	err = os.Mkdir(*config.Dir+"/"+bucketName, 0o755)
	if err != nil {
		storage.WriteXMLError(w, "Error status conflict", 409)
		return
	}

	bucket := &storage.Bucket{
		Name:             bucketName,
		CreationTime:     time.Now(),
		LastModifiedTime: time.Now(),
		Status:           "Marked for deletion",
	}

	err = storage.PutInfoCSV(bucket, w)
	if err != nil {
		storage.WriteXMLError(w, "Error status conflict", 409)
		return
	}

	err = storage.UpdateBucketMetadata(bucket, bucketName)
	if err != nil {
		storage.WriteXMLError(w, "Error status conflict", 409)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteBucketHandler(w http.ResponseWriter, r *http.Request) {
	bucketName := r.PathValue("bucket")

	bucket := &storage.Bucket{
		Name: bucketName,
	}

	err := storage.UpdateBucketMetadata(bucket, bucketName)
	if err != nil {
		log.Printf("Failed to update bucket metadata: %v", err)
		return
	}

	err = os.RemoveAll(*config.Dir + "/" + bucketName)
	if err != nil {
		storage.WriteXMLError(w, "Bucket is not empty", http.StatusConflict)
		return
	}
	err = DeleteBucketFromCSV(bucketName, w)
	if err != nil {
		log.Printf("Failed to delete bucket from CSV: %v", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func DeleteBucketFromCSV(bucketName string, w http.ResponseWriter) error {
	csvFile, err := os.OpenFile(*config.Dir+"/"+"buckets.csv", os.O_RDWR, 0o644)
	log.Print(err)
	if err != nil {
		storage.WriteXMLError(w, "Error opening CSV file", http.StatusConflict)
		return err
	}
	defer csvFile.Close()

	reader := csv.NewReader(csvFile)
	records, err := reader.ReadAll()
	if err != nil {
		storage.WriteXMLError(w, "Error reading CSV file", http.StatusConflict)
		return err
	}

	var updatedRecords [][]string
	found := false
	for _, record := range records {
		if record[0] == bucketName {
			found = true
			continue
		}
		updatedRecords = append(updatedRecords, record)
	}

	if !found {
		storage.WriteXMLError(w, "Bucket not found in CSV", http.StatusNotFound)
		return fmt.Errorf("bucket %s not found in CSV", bucketName)
	}

	csvFile.Truncate(0)
	csvFile.Seek(0, 0)
	writer := csv.NewWriter(csvFile)
	err = writer.WriteAll(updatedRecords)
	if err != nil {
		storage.WriteXMLError(w, "Error writing to CSV file", http.StatusInternalServerError)
		return err
	}
	writer.Flush()

	return nil
}

func ListBucketsHandler(w http.ResponseWriter, r *http.Request) {
	buckets, err := storage.ReadBuckets(*config.Dir + "/" + "buckets.csv")
	if err != nil {
		storage.WriteXMLError(w, "Error status conflict", 409)
		return
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)

	if err := xml.NewEncoder(w).Encode(buckets); err != nil {
		storage.WriteXMLError(w, "Error status conflict", http.StatusConflict)
		return
	}
}
