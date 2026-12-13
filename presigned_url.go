package main

import (
	"context"
	"fmt"
	"time"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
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
