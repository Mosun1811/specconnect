package controllers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"specconnect/config"
	"specconnect/models"
)

func UploadDocument(w http.ResponseWriter, r *http.Request) {
	// Limit upload size to 10MB
	r.ParseMultipartForm(10 << 20)

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File not provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	specType := r.FormValue("specType") // "raw" or "pack"
	specID := r.FormValue("specID")

	if specType != "raw" && specType != "pack" {
		http.Error(w, "Invalid spec type", http.StatusBadRequest)
		return
	}

	fileName := fmt.Sprintf("%s_%s", specType, handler.Filename)
	filePath := filepath.Join("uploads", fileName)

	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Failed to copy file", http.StatusInternalServerError)
		return
	}

	// Save file metadata
	doc := models.Document{
		FileName:   handler.Filename,
		FilePath:   filePath,
		SpecType:   specType,
		UploadedBy: r.Context().Value("user_id").(uint),
	}

	fmt.Sscanf(specID, "%d", &doc.SpecID)

	if err := config.DB.Create(&doc).Error; err != nil {
		http.Error(w, "Could not save document metadata", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "File uploaded successfully")
}
