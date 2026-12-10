package telemetry

import (
	"log"
	"os"
	"time"

	"github.com/microsoft/ApplicationInsights-Go/appinsights"
)

var Client appinsights.TelemetryClient

// Init initializes the Application Insights client
func Init() {
	instrumentationKey := os.Getenv("APP_INSIGHTS_KEY")
	if instrumentationKey == "" {
		log.Println("WARNING: APP_INSIGHTS_KEY is not set. Telemetry will be disabled.")
		// Create a dummy client so calls don't panic
		telemetryConfig := appinsights.NewTelemetryConfiguration("")
		Client = appinsights.NewTelemetryClientFromConfig(telemetryConfig)
		return
	}

	telemetryConfig := appinsights.NewTelemetryConfiguration(instrumentationKey)

	// Configure max batch size and interval for faster flushes
	telemetryConfig.MaxBatchSize = 8192
	telemetryConfig.MaxBatchInterval = 2 * time.Second

	Client = appinsights.NewTelemetryClientFromConfig(telemetryConfig)
	log.Println("Application Insights telemetry initialized successfully.")
}

// Shutdown ensures all pending telemetry is flushed before exit
func Shutdown() {
	if Client != nil {
		select {
		case <-Client.Channel().Close(10 * time.Second):
			log.Println("Telemetry flushed successfully.")
		case <-time.After(10 * time.Second):
			log.Println("Timeout while flushing telemetry.")
		}
	}
}

// TrackEvent tracks a custom event with optional properties
func TrackEvent(name string, properties map[string]string) {
	if Client != nil {
		event := appinsights.NewEventTelemetry(name)
		for k, v := range properties {
			event.Properties[k] = v
		}
		Client.Track(event)
	}
}

// TrackMetric tracks a custom numeric metric
func TrackMetric(name string, value float64) {
	if Client != nil {
		metric := appinsights.NewMetricTelemetry(name, value)
		Client.Track(metric)
	}
}

// TrackDependency tracks a dependency call (e.g. database, HTTP API)
func TrackDependency(name, target, dependencyType string, success bool, duration time.Duration) {
	if Client != nil {
		dependency := appinsights.NewRemoteDependencyTelemetry(name, target, dependencyType, success)
		dependency.Duration = duration
		Client.Track(dependency)
	}
}

// TrackException tracks an error
func TrackException(err error) {
	if Client != nil {
		exception := appinsights.NewExceptionTelemetry(err)
		Client.Track(exception)
	}
}

// TrackTrace tracks a log message
func TrackTrace(message, severity string) {
	if Client != nil {
		sevLevel := appinsights.Information
		switch severity {
		case "WARN":
			sevLevel = appinsights.Warning
		case "ERROR":
			sevLevel = appinsights.Error
		}
		trace := appinsights.NewTraceTelemetry(message, sevLevel)
		Client.Track(trace)
	}
}
