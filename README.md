# triple-s

## Abstract

`triple-s` is a simplified version of Amazon S3 (Simple Storage Service) object storage, implemented in Go. It provides a REST API for clients to manage buckets and objects, including operations such as creating, listing, and deleting buckets, as well as uploading, retrieving, and deleting files. This project helped me to understand core cloud storage concepts, RESTful API design, and basic networking.

## Context

Cloud storage services like Amazon S3 allow seamless file storage and retrieval across the internet. They organize data into **buckets** and manage **objects** (files) within these buckets, supporting metadata, versioning, and data access via REST APIs.

`triple-s` simplifies this concept to focus on the essentials:

- **Buckets:** Containers for storing files.
- **Objects:** Files stored within buckets, including metadata like size, content type, and timestamps.
- **REST API:** HTTP-based interface to interact with the storage system.
- **XML Responses:** All API responses conform to Amazon S3 XML formatting.

This project provides hands-on experience with REST API design, data management, and file storage systems.

## Technologies / Dependencies

* **Programming Language:** Go (1.23+)
* **Standard Packages Used:**

  * `net/http` – HTTP server and request handling
  * `encoding/csv` – CSV metadata storage
  * `os` / `io/ioutil` – File system operations
  * `regexp` – Bucket and object name validation
  * `time` – Timestamps for metadata

**Prerequisites:**

* Go 1.23+ installed on your system
* UNIX-like OS with proper file system permissions

## Features

### Bucket Management

Buckets are storage containers for objects.

**API Endpoints:**

1. **Create Bucket**

   * Method: `PUT`
   * Endpoint: `/{BucketName}`
   * Validates bucket names (3-63 chars, lowercase letters, numbers, hyphens, periods)
   * Returns `200 OK` or error codes `400 Bad Request`, `409 Conflict`.

2. **List Buckets**

   * Method: `GET`
   * Endpoint: `/`
   * Returns XML list of all buckets with metadata.
   * Status: `200 OK`

3. **Delete Bucket**

   * Method: `DELETE`
   * Endpoint: `/{BucketName}`
   * Bucket must exist and be empty.
   * Status: `204 No Content` or errors `404 Not Found`, `409 Conflict`.

**Bucket Metadata Storage:** `buckets.csv`

### Object Operations

Objects are files stored in buckets.

**API Endpoints:**

1. **Upload Object**

   * Method: `PUT`
   * Endpoint: `/{BucketName}/{ObjectKey}`
   * Stores file in `data/{BucketName}/{ObjectKey}`
   * Updates `objects.csv` metadata.
   * Status: `200 OK`

2. **Retrieve Object**

   * Method: `GET`
   * Endpoint: `/{BucketName}/{ObjectKey}`
   * Returns binary content with proper `Content-Type`.
   * Status: `200 OK` or `404 Not Found`

3. **Delete Object**

   * Method: `DELETE`
   * Endpoint: `/{BucketName}/{ObjectKey}`
   * Removes file and updates metadata.
   * Status: `204 No Content` or `404 Not Found`

**Object Metadata Storage:** `data/{BucketName}/objects.csv`
Columns: `ObjectKey`, `Size`, `ContentType`, `LastModified`.

### Directory Structure

```
data/
├─ bucket1/
│  ├─ objects.csv
│  └─ file1.png
├─ bucket2/
│  ├─ objects.csv
│  └─ file2.txt
```

### Architecture Overview

```
+---------------------------+
|       HTTP Client         |
+------------+--------------+
             |
             v
+---------------------------+
|       triple-s Server     |
|---------------------------|
|  REST API Endpoints       |
|  Bucket Management        |
|  Object Operations        |
+------------+--------------+
             |
             v
+---------------------------+
|       File System         |
| data/{Bucket}/{Object}    |
| CSV Metadata Storage      |
+---------------------------+
```

**Flow Summary:**

1. Client sends HTTP requests (PUT, GET, DELETE).
2. Server validates bucket/object names and paths.
3. Server reads/writes files in the corresponding bucket directory.
4. Metadata CSV files are updated with each operation.
5. Proper XML responses are returned to the client.

### Error Handling

* File access errors handled gracefully.
* Proper HTTP status codes for missing buckets (`404`), duplicates (`409`), or invalid requests (`400`).

## Usage

**1. Run the program in terminal**
```bash
# Build the project
$ go build -o triple-s ./cmd/main.go
```

```bash
# Run the project
$ ./triple-s -port=8080
```

**2. Use Endpoints:**

1. **Bucket Creation**

   ```bash
   PUT /my-bucket
   Response: 200 OK
   ```

2. **Object Upload**

   ```bash
   PUT /my-bucket/photo.png
   Body: binary file data
   Response: 200 OK
   ```

3. **Object Retrieval**

   ```bash
   GET /my-bucket/photo.png
   Response: 200 OK, binary content
   ```

4. **Object Deletion**

   ```bash
   DELETE /my-bucket/photo.png
   Response: 204 No Content
   ```
---
## Future Improvements / Known Issues

* **Authentication & Authorization:** Currently, all operations are public. Adding AWS-style signature authentication is a future improvement.
* **Concurrency Handling:** Metadata CSV files may have race conditions in highly concurrent scenarios. Switching to a proper database could improve safety.
* **Versioning:** S3 supports versioning for objects. Not implemented yet.
* **Performance Optimization:** Large file uploads/downloads may require streaming instead of reading entire files into memory.
* **Logging:** Current logging is minimal. Enhanced structured logging could improve debugging and monitoring.



## Troubleshooting

If you encounter issues:
```bash
$ ./triple-s --help
Simple Storage Service.

Usage:
  triple-s [-port <N>] [-dir <S>]
  triple-s --help

Options:
  --help     Show this help message.
  --port N   Port number
  --dir S    Path to storage directory
```