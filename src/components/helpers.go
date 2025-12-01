package data_parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// File contains information about a file
type File struct {
	Name     string
	Location string
	Content  []byte
}

// GetFiles returns a list of files in the given directory
func GetFiles(directory string) ([]File, error) {
	files := make([]File, 0)

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err!= nil {
			return err
		}

		if!info.IsDir() {
			file := File{
				Name:     info.Name(),
				Location: path,
			}

			file.Content, err = ioutil.ReadFile(path)
			if err!= nil {
				log.Println(err)
			}

			files = append(files, file)
		}

		return nil
	})

	return files, err
}

// LoadJSON loads JSON data from a file
func LoadJSON(file *File) (*map[string]interface{}, error) {
	var data map[string]interface{}

	err := json.Unmarshal(file.Content, &data)
	if err!= nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return &data, nil
}

// LoadJSONFile loads JSON data from a file and returns the root object
func LoadJSONFile(filePath string) (*map[string]interface{}, error) {
	files, err := GetFiles(filepath.Dir(filePath))
	if err!= nil {
		return nil, err
	}

	for _, file := range files {
		if strings.HasSuffix(file.Name, ".json") && file.Location == filepath.Dir(filePath) {
			return LoadJSON(&file)
		}
	}

	return nil, errors.New("no JSON file found in the same directory")
}