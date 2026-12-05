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
	"strings"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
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

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	const maxMemory = 10 << 20 // 10 MB
	r.ParseMultipartForm(maxMemory)

	file, header, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse form file", err)
		return
	}

	fileType := header.Header.Get("Content-Type")
	if fileType == "" {
		respondWithError(w, http.StatusBadRequest, "Missing Content-Type for thumbnails", nil)
		return
	}
	mediatype, _, err := mime.ParseMediaType(fileType)
	if mediatype != "image/jpg" && mediatype != "image/png" {
		respondWithError(w, http.StatusBadRequest, "Error: image is not jpg or png", err)
		return
	}
	var fileExtension = ""
	fileTypeSlice := strings.Split(fileType, "/")
	if len(fileTypeSlice) < 2 {
		fileExtension = "/bin"
	} else {
		fileExtension = fileTypeSlice[1]
	}

	key := make([]byte, 32)
	_, err = rand.Read(key)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error generating random key", err)
		return
	}
	urlStr := base64.URLEncoding.EncodeToString(key)

	fileLink := fmt.Sprintf("%s.%s", urlStr, fileExtension)
	fileName := filepath.Join(cfg.assetsRoot, fileLink)
	createdFile, err := os.Create(fileName)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating file", err)
		return
	}
	defer createdFile.Close()

	if _, err = io.Copy(createdFile, file); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error copying file to disk", err)
		return
	}

	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't find video", err)
		return
	}
	if video.CreateVideoParams.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "Not authorized to update this video", nil)
		return
	}
	fullURL := fmt.Sprintf("http://localhost:%s/%s", cfg.port, fileName)
	video.ThumbnailURL = &fullURL

	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update video", err)
		return
	}

	respondWithJSON(w, http.StatusOK, video)
}
