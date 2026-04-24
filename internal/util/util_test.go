package util

import (
	"testing"
)

func TestOriginalFileNameSimple(t *testing.T) {
	fileName := "testfile.jpg"
	uniqueFileName := UniquenessFileName(fileName)

	originalFileName := GetOriginalFileName(uniqueFileName)

	if originalFileName != fileName {
		t.Errorf("Expected original file name to be %s, but got %s", fileName, originalFileName)
	}
}

func TestOriginalFileNameNone(t *testing.T) {
	fileName := "testfile.jpg"
	uniqueFileName := "testfile.jpg"

	originalFileName := GetOriginalFileName(uniqueFileName)

	if originalFileName != fileName {
		t.Errorf("Expected original file name to be %s, but got %s", fileName, originalFileName)
	}
}

func TestOriginalFileNameDoubleSeparator(t *testing.T) {
	fileName := "testfile_test.jpg"
	uniqueFileName := UniquenessFileName(fileName)

	originalFileName := GetOriginalFileName(uniqueFileName)

	if originalFileName != fileName {
		t.Errorf("Expected original file name to be %s, but got %s, while unique file name is %s", fileName, originalFileName, uniqueFileName)
	}
}
