# Triple-S

`Triple-S` is a simple file storage system built in Go that allows you to perform operations like **creating buckets**, **uploading objects**, **retrieving objects**, and **deleting objects**. The project is designed to demonstrate object storage concepts and help developers understand basic file management systems.

## Project Structure

### ├── cmd/
Contains the entry point for the application.

- **main.go**: The main application entry point, where the server or CLI execution is triggered.

### ├── internal/
Contains the core logic of the application, divided by buckets and objects management.

- **bucket/**: Contains the logic related to bucket creation, deletion, and listing.
  - **create_bucket.go**: Logic for creating a new bucket.
  - **delete_bucket.go**: Logic for deleting a bucket.
  - **get_buckets.go**: Logic for listing existing buckets.
  - **utils.go**: Utility functions used across the bucket-related operations.

- **object/**: Contains the logic for object management, like uploading, deleting, and fetching objects.
  - **delete_object.go**: Logic for deleting objects within a bucket.
  - **get_object.go**: Logic for retrieving objects from a bucket.
  - **upload_object.go**: Logic for uploading objects into a bucket.
  - **utils.go**: Utility functions used across object-related operations.

- **utils/**: Contains utility functions that help with various operations throughout the project.
  - **utils.go**: General utility functions that are used across the project.

### ├── pkg/
Contains reusable utility files and functions.

- **buckets.go**: Contains utility functions for managing buckets.
- **strings.go**: Contains string-related helper functions.

### ├── storage/
Contains the data storage files.

- **buckets.csv**: A CSV file containing metadata about the buckets.
- **hello/**: A folder representing a bucket with objects.
  - **my.png**: An example object (image) in the bucket.
  - **objects.csv**: A CSV file containing metadata about the objects stored in the "hello" bucket.

### ├── to-do.txt
A text file listing project tasks and items to complete.

## Installation

1. Clone the repository:
    ```bash
    git clone https://github.com/your-username/triple-s.git
    cd triple-s
    ```

2. Install dependencies:
    ```bash
    go mod tidy
    ```

## Usage

### Running the Application

To run the application, execute the following command:

```bash
go run cmd/main.go
```

### Available Operations

#### 1. Create Bucket
Creates a new bucket.

- **Endpoint**: `POST /buckets/{bucketName}`
- **Description**: This operation creates a new bucket with the specified `bucketName`.
- **Request Example**:

    ```bash
    curl -X POST http://localhost:8080/buckets/myBucket
    ```

#### 2. Delete Bucket
Deletes an existing bucket.

- **Endpoint**: `DELETE /buckets/{bucketName}`
- **Description**: This operation deletes the bucket identified by `bucketName`.
- **Request Example**:

    ```bash
    curl -X DELETE http://localhost:8080/buckets/myBucket
    ```

#### 3. List Buckets
Lists all available buckets.

- **Endpoint**: `GET /buckets`
- **Description**: This operation retrieves a list of all buckets.
- **Request Example**:

    ```bash
    curl http://localhost:8080/buckets
    ```

#### 4. Upload Object
Uploads an object to a specific bucket.

- **Endpoint**: `PUT /buckets/{bucketName}/{objectName}`
- **Description**: This operation uploads an object (`objectName`) to the specified bucket (`bucketName`). The object can be a file or data that you want to store in the bucket.
- **Request Example**:

    ```bash
    curl -X PUT -F "file=@/path/to/file.png" http://localhost:8080/buckets/myBucket/myObject
    ```

#### 5. Delete Object
Deletes an object from a specific bucket.

- **Endpoint**: `DELETE /buckets/{bucketName}/{objectName}`
- **Description**: This operation deletes the object (`objectName`) from the specified bucket (`bucketName`).
- **Request Example**:

    ```bash
    curl -X DELETE http://localhost:8080/buckets/myBucket/myObject
    ```

#### 6. Get Object
Retrieves an object from a specific bucket.

- **Endpoint**: `GET /buckets/{bucketName}/{objectName}`
- **Description**: This operation retrieves the object (`objectName`) from the specified bucket (`bucketName`).
- **Request Example**:

    ```bash
    curl http://localhost:8080/buckets/myBucket/myObject
    ```
