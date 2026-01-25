package utils

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
)

var (
	BaseDir        = "data/"
	BucketsCSV     = "buckets.csv"
	BucketsCSVPath = BaseDir + BucketsCSV
	ObjectsCSV     = "objects.csv"
	Logger         = slog.New(slog.NewTextHandler(os.Stdout, nil))
)

func CreateInitialBucketsCSV(filePath string) error {
	// VERY DANGEROUS: removes all the existing data in BaseDir folder before initialization
	if err := os.RemoveAll(BaseDir); err != nil {
		return err
	}

	err := os.MkdirAll(BaseDir, 0o755)
	if err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write CSV header
	header := []string{"Name", "CreationTime", "LastModifiedTime", "Status"}
	if err := writer.Write(header); err != nil {
		return err
	}

	Logger.Info("buckets.csv file successfully created!")
	return nil
}

func Help() {
	fmt.Println("Simple Storage Service.\n\n**Usage:**\n    triple-s [-port <N>] [-dir <S>]\n    triple-s --help\n\n**Options:**\n- --help     Show this screen.\n- --port N   Port number\n- --dir S    Path to the directory")
}
