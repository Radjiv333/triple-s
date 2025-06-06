package main

import (
	"flag"
	"log"
	"net/http"

	"triple-s/internal/bucket"
	"triple-s/internal/object"
	"triple-s/internal/utils"
)

func main() {
	// Flags
	argHelp := flag.Bool("help", false, "Shows the usage of the program")
	argPort := flag.String("port", "8080", "Initializes port")
	argDir := flag.String("dir", "", "Establishes path to store all the buckets")
	flag.Parse()

	if *argHelp {
		utils.Help()
		return
	}
	if *argDir != "" {
		utils.BaseDir = *argDir + "/"
		utils.BucketsCSVPath = utils.BaseDir + utils.BucketsCSV
	}

	// Creating initual buckets.csv file
	filePath := utils.BucketsCSVPath
	err := utils.CreateInitialBucketsCSV(filePath)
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

	utils.Logger.Info("Server is starting at port:" + *argPort + " ...")

	log.Fatal(http.ListenAndServe(":"+*argPort, nil))
}
