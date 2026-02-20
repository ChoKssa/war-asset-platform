package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func EnsureDir(dirName string) error {
	err := os.MkdirAll(dirName, os.ModePerm)
	if err != nil {
		return fmt.Errorf("error creating directory: %v", err)
	}
	return nil
}

func DailyLogFile(basePath string) (*os.File, error) {
	currentDay := time.Now().Format("20060102")
	filename := fmt.Sprintf("log_%s.log", currentDay)
	filePath := filepath.Join(basePath, filename)

	return os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
}
