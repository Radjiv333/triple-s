package bucket

import (
	"encoding/csv"
	"encoding/xml"
	"net/http"
	"os"

	"triple-s/internal/utils"
)

type Bucket struct {
	XMLName          xml.Name `xml:"bucket"`
	Name             string   `xml:"name"`
	CreationTime     string   `xml:"creationTime"`
	LastModifiedTime string   `xml:"lastModifiedTime"`
	Status           string   `xml:"status"`
}

type Buckets struct {
	XMLName xml.Name `xml:"buckets"`
	List    []Bucket `xml:"bucket"`
}

func GetBuckets(w http.ResponseWriter, r *http.Request) {
	logger.Info("GetBuckets() function is operating at the current moment!")
	var filePath string = utils.Storage

	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "Failed to open CSV: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		http.Error(w, "Failed to read CSV file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var buckets []Bucket
	for i, row := range records {
		if i == 0 {
			continue // skip header
		}
		if len(row) < 4 {
			continue // skip malformed rows
		}
		bucket := Bucket{
			Name:             row[0],
			CreationTime:     row[1],
			LastModifiedTime: row[2],
			Status:           row[3],
		}
		buckets = append(buckets, bucket)
	}

	response := Buckets{List: buckets}

	// Marshal to XML
	xmlData, err := xml.MarshalIndent(response, "", "    ")
	if err != nil {
		http.Error(w, "Failed to encode XML: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set content type and write response
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	w.Write(xmlData)
}
