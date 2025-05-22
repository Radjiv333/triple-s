package main

import (
	"log"
	"net/http"
	"triple-s/internal/bucket"
)

func main() {

	http.HandleFunc("PUT /data/{BucketName}", bucket.CreateBucket)

	log.Fatal(http.ListenAndServe(":8080", nil))

}
