package r2

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
)

var R2 *R2Config

type R2Config struct {
	Client     *s3.Client
	BucketName string
	PublicURL  string
	Presign    *s3.PresignClient
}

func LoadR2() {
	accountId := os.Getenv("R2_ACCOUNT_ID")
	accessKey := os.Getenv("R2_ACCESS_KEY")
	secretKey := os.Getenv("R2_SECRET_KEY")
	bucket := os.Getenv("R2_BUCKET_NAME")
	publicURL := os.Getenv("R2_PUBLIC_URL")
	apiEndpoint := os.Getenv("R2_API_ENDPOINT")

	if accountId == "" || accessKey == "" || secretKey == "" || bucket == "" || publicURL == "" {
		log.Fatal("Missing R2 environment variables")
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			accessKey,
			secretKey,
			"",
		)),
		config.WithRegion("auto"),
		config.WithBaseEndpoint(apiEndpoint),
	)

	if err != nil {
		log.Fatal("Failed to load config")
	}

	client := s3.NewFromConfig(cfg)
	presign := s3.NewPresignClient(client)

	R2 = &R2Config{
		Client:     client,
		BucketName: bucket,
		PublicURL:  publicURL,
		Presign:    presign,
	}

}

func UploadFile(f io.Reader, newName string) error {
	_, err := R2.Client.PutObject(
		context.TODO(),
		&s3.PutObjectInput{
			Bucket: &R2.BucketName,
			Key:    &newName,
			Body:   f,
		})

	return err
}

func GeneratePresignUrl(fileName string) fiber.Map {
	key := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), fileName)

	presignParams := &s3.PutObjectInput{
		Bucket: &R2.BucketName,
		Key:    &key,
	}

	res, err := R2.Presign.PresignPutObject(
		context.TODO(),
		presignParams,
		func(opts *s3.PresignOptions) {
			opts.Expires = 10 * time.Minute
		},
	)

	if err != nil {
		log.Fatal("Failed")
	}

	return fiber.Map{
		"signed_url": res.URL,
		"method":     "PUT",
		"key":        key,
		"public_url": fmt.Sprintf("%s/%s", R2.PublicURL, key),
		"expires_in": "10m",
	}
}
