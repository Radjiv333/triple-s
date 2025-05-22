package bucket

import (
	"net/http"
)

var (
	InvalidBucketLength = "Invalid bucket lenght"
	HelloWord           = "Hello world"
)

func CreateBucket(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprint(w, "Created bucket!")
	bucket := r.URL.Path[6:]
	bucketLen := len(bucket)
	if bucketLen < 3 || bucketLen > 63 {
		http.Error(w, InvalidBucketLength, http.StatusBadRequest)
	}
	for i := 0; i < len(bucket); i++ {
		if !(bucket[i] == 45 || bucket[i] == 46 || (bucket[i] >= 48 && bucket[i] <= 57) || (bucket[i] >= 97 && bucket[i] <= 122)) {
			http.Error(w, InvalidBucketLength, http.StatusBadRequest)
		}
	}

}
