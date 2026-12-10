package config

import (
	"context"
	"log"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/keyvault/azsecrets"
)

type Config struct {
	DatabaseURL      string
	ServiceBusConn   string
	QueueName        string
	AppInsightsKey   string
	GrpcPort         string
	SendGridAPIKey   string
	TwilioAccountSID string
	TwilioAuthToken  string
	TwilioPhone      string
}

func Load() *Config {
	cfg := &Config{
		DatabaseURL:      os.Getenv("POSTGRES_CONN"),
		ServiceBusConn:   os.Getenv("SERVICE_BUS_CONN"),
		QueueName:        os.Getenv("SERVICE_BUS_QUEUE"),
		AppInsightsKey:   os.Getenv("APP_INSIGHTS_KEY"),
		GrpcPort:         os.Getenv("GRPC_PORT"),
		SendGridAPIKey:   os.Getenv("SENDGRID_API_KEY"),
		TwilioAccountSID: os.Getenv("TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:  os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioPhone:      os.Getenv("TWILIO_PHONE_NUMBER"),
	}

	if cfg.DatabaseURL == "" {
		log.Println("POSTGRES_CONN is empty.")
	}

	if cfg.ServiceBusConn == "" {
		log.Println("SERVICE_BUS_CONNECTION_STRING is empty.")
	}

	return cfg
}

func GetSecretFromKeyVault(vaultURL, secretName string) (string, error) {
	creds, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return "", err
	}

	client, err := azsecrets.NewClient(vaultURL, creds, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.GetSecret(context.Background(), secretName, "", nil)
	if err != nil {
		return "", err
	}

	return *resp.Value, nil
}
