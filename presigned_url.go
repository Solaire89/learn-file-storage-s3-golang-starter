package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/database"
)

func generatePresignedURL(s3Client *s3.Client, bucket, key string, expireTime time.Duration) (string, error) {
	newPresignClient := s3.NewPresignClient(s3Client)
	presignedObject, err := newPresignClient.PresignGetObject(
		context.Background(),
		&s3.GetObjectInput{
			Bucket: &bucket,
			Key:    &key,
		},
		s3.WithPresignExpires(expireTime),
	)
	if err != nil {
		return "", fmt.Errorf("error getting objects to client: %v", err)
	}
	presignedURL := v4.PresignedHTTPRequest{URL: presignedObject.URL}
	return presignedURL.URL, nil
}

func (cfg *apiConfig) dbVideoToSignedVideo(video database.Video) (database.Video, error) {
	if video.VideoURL == nil {
		return database.Video{}, fmt.Errorf("video url pointer to nil")
	}
	splitVideo := strings.Split(*video.VideoURL, ",")
	if len(splitVideo) != 2 {
		return database.Video{}, fmt.Errorf("incomplete bucket and/or key")
	}
	presignedURL, err := generatePresignedURL(
		cfg.s3Client,
		splitVideo[0],
		splitVideo[1],
		time.Duration(time.Duration.Minutes(5)),
	)
	if err != nil {
		return database.Video{}, fmt.Errorf("error creating presigned url: %v", err)
	}
	video.VideoURL = &presignedURL
	return video, nil
}
