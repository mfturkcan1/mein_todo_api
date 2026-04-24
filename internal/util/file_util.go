package util

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
)

const (
	FilePrefixSeparator = "_"
)

func GetOriginalFileName(fileName string) string {
	parts := strings.Split(fileName, FilePrefixSeparator)

	partsLen := len(parts)

	if partsLen < 2 {
		return fileName
	}

	if partsLen == 2 {
		return parts[1]
	}

	newFileName := parts[1]
	for i := 2; i < partsLen; i++ {
		newFileName += FilePrefixSeparator + parts[i]
	}
	return newFileName
}

func GetFilesFromContext(c echo.Context, formFieldName string, uniqueFileName bool) (*[]string, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, err
	}
	files := form.File[formFieldName]

	fileNames := make([]string, 0)

	for _, file := range files {
		// Source
		src, err := file.Open()
		if err != nil {
			if src != nil {
				_ = src.Close()
			}
			return nil, err
		}

		newFileName := UniquenessFileName(file.Filename)

		// Destination
		dst, err := os.Create(newFileName)
		if err != nil {
			if dst != nil {
				_ = dst.Close()
			}
			return nil, err
		}

		// Copy
		if _, err = io.Copy(dst, src); err != nil {
			return nil, err
		}

		fileNames = append(fileNames, newFileName)

		_ = src.Close()
		_ = dst.Close()
	}

	return &fileNames, nil
}

type FileWithMatchField struct {
	OriginalFileName string `json:"original_file_name"`
	FileName         string `json:"file_name"`
	MatchField       string `json:"match_field"`
}

func GetFilesFromContextWithName(c echo.Context, formFieldName string, uniqueFileName bool, matchFieldsFormName string) (*[]FileWithMatchField, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, err
	}
	files := form.File[formFieldName]

	matchFieldsCombined := form.Value[matchFieldsFormName]

	matchFields := strings.Split(matchFieldsCombined[0], ",")

	if len(files) != len(matchFields) {
		return nil, fmt.Errorf("the number of files and match fields do not match")
	}

	fileWithMatchFields := make([]FileWithMatchField, 0)

	for i, file := range files {
		// Source
		src, err := file.Open()
		if err != nil {
			if src != nil {
				_ = src.Close()
			}
			return nil, err
		}

		newFileName := UniquenessFileName(file.Filename)

		// Destination
		dst, err := os.Create(newFileName)
		if err != nil {
			if dst != nil {
				_ = dst.Close()
			}
			return nil, err
		}

		// Copy
		if _, err = io.Copy(dst, src); err != nil {
			return nil, err
		}

		fileWithMatchFields = append(fileWithMatchFields, FileWithMatchField{
			OriginalFileName: file.Filename,
			FileName:         newFileName,
			MatchField:       matchFields[i],
		})

		_ = src.Close()
		_ = dst.Close()
	}

	return &fileWithMatchFields, nil
}

func GetFileFromContext(c echo.Context, formFieldName string, uniqueFileName bool) (*string, error) {
	file, err := c.FormFile(formFieldName)
	if err != nil {
		return nil, err
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}

	defer func() {
		if err := src.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	newFileName := UniquenessFileName(file.Filename)

	dst, err := os.Create(newFileName)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err := dst.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	if _, err = io.Copy(dst, src); err != nil {
		return nil, err
	}

	return &newFileName, nil
}

func UniquenessFileName(fileName string) string {
	fileName = strings.ReplaceAll(fileName, " ", "")

	randomText := RandomCrock(6)
	newFileName := randomText + FilePrefixSeparator + fileName
	return newFileName
}

func CalculateFileHash(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func ContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}
