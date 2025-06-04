package object

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"triple-s/internal/bucket"
	"triple-s/internal/utils"
)

func GetObject(w http.ResponseWriter, r *http.Request) {
	logger.Info("GetObject() function is operating at the current moment!")
	directories := strings.Split(r.URL.Path, "/")
	var bucketName string
	var objectName string

	if len(directories) == 4 {
		bucketName = directories[2]
		objectName = directories[3]
	}

	bucketExists, err := bucket.BucketExists(bucketName, utils.Storage)
	if err != nil {
		http.Error(w, "Checking for bucket uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !bucketExists {
		http.Error(w, "Bucket does not exist!", http.StatusBadRequest)
		return
	}

	objectExists, err := ObjectExists(bucketName, objectName)
	if err != nil {
		http.Error(w, "Checking for object uniqueness went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	} else if !objectExists {
		http.Error(w, "Object does not exist!", http.StatusBadRequest)
		return
	}

	filePath := utils.Base + bucketName + "/" + objectName
	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "Could not open the file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := filepath.Ext(objectName)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		// Fallback: detect from content
		buffer := make([]byte, 512)
		n, _ := file.Read(buffer)
		contentType = http.DetectContentType(buffer[:n])

		// Reset file reader after reading
		file.Seek(0, io.SeekStart)
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	io.Copy(w, file)
	
}
