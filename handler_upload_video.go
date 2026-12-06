package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadVideo(w http.ResponseWriter, r *http.Request) {
	var uploadLimit int64 = 1 << 30 // 1 GB
	http.MaxBytesReader(w, r.Response.Request.Body, uploadLimit)

	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error getting video from database", err)
		return
	}

	if userID != video.UserID {
		respondWithError(w, http.StatusUnauthorized, "Error: Unauthorized", err)
		return
	}

	file, header, err := r.FormFile("video")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error getting file from memory", err)
		return
	}
	defer file.Close()

	fileType := header.Header.Get("Content-Type")

	fileExtension, _, err := mime.ParseMediaType(fileType)
	if fileExtension != "video/mp4" {
		respondWithError(w, http.StatusBadRequest, "File type not supported", err)
		return
	}

	tempFile, err := os.CreateTemp("", "tubely_temp.mp4")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating temp file", err)
		return
	}
	defer os.Remove("tubely_temp.mp4")
	defer tempFile.Close()

	if _, err = io.Copy(tempFile, file); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error copying file to temp file", err)
		return
	}

	key := make([]byte, 32)
	_, err = rand.Read(key)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error generating random key", err)
		return
	}
	fileKey := base64.URLEncoding.EncodeToString(key)

	fileLink := fmt.Sprintf("%s.%s", fileKey, fileExtension)
	fileName := filepath.Join(cfg.assetsRoot, fileLink)
	createdFile, err := os.Create(fileName)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating file", err)
		return
	}
	defer createdFile.Close()

	file.Seek(0, io.SeekStart)
	cfg.s3Client.PutObject(r.Context(),
		&s3.PutObjectInput{
			Bucket:      &cfg.s3Bucket,
			Key:         &fileKey,
			Body:        tempFile,
			ContentType: &fileExtension,
		},
	)
}
