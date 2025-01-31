package handlers

import (
	"encoding/xml"
	"net/http"
	"triple-s/config"
	"triple-s/utils/storage"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		storage.DataHandler()
		RootList(w, r)
	default:
		storage.WriteXMLError(w, "method not founded", http.StatusMethodNotAllowed)
		return
	}
}

func RootList(w http.ResponseWriter, r *http.Request) {
	buckets, err := storage.ReadBuckets(*config.Dir + "/" + "buckets.csv")
	if err != nil {
		storage.WriteXMLError(w, "Error reading buckets", http.StatusInternalServerError)
		return
	}

	xmlResponse, err := xml.Marshal(buckets)
	if err != nil {
		storage.WriteXMLError(w, "Error creating XML response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	w.Write(xmlResponse)
}
