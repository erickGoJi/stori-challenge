package main

import (
	"context"
	"net/url"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/zap"

	"github.com/erickGoJi/stori-challenge/internal/infra/csvreader"
	"github.com/erickGoJi/stori-challenge/internal/infra/email"
	"github.com/erickGoJi/stori-challenge/internal/service"
)

var (
	Log    *zap.SugaredLogger
	Sender email.IEmailSender
	Reader csvreader.ICSVReader
)

func initialize() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()
	zap.ReplaceGlobals(logger)
	Log = logger.Sugar()

	Sender, err = email.LoadConfig(Log, "smtp_config.json")
	if err != nil {
		panic(err)
	}

	Reader = csvreader.CSVReader{Logger: Log}
}

func handler(ctx context.Context, s3Event events.S3Event) error {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}

	s3Client := s3.NewFromConfig(cfg)

	for _, record := range s3Event.Records {
		bucket := record.S3.Bucket.Name
		rawKey := record.S3.Object.Key
		key, _ := url.QueryUnescape(strings.TrimSpace(rawKey))

		Log.Infof("Processing file: s3://%s/%s", bucket, key)

		obj, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})
		if err != nil {
			Log.Errorf("Failed to get object from S3: %v", err)
			return err
		}
		defer obj.Body.Close()

		txs, err := Reader.ParseReader(obj.Body)
		if err != nil {
			Log.Errorf("Failed to parse CSV: %v", err)
			return err
		}

		summary := service.ProcessTransactions(Log, txs)

		if err := Sender.SendSummaryEmail(summary, "stori@challenge.com"); err != nil {
			Log.Errorf("Failed to send email: %v", err)
			return err
		}
	}

	return nil
}

func main() {
	initialize()
	lambda.Start(handler)
}
