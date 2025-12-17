package processor

import (
	"github.com/observer/backend/shared/models"
	"github.com/observer/backend/shared/utils"
)

// Transformer transforms events from agent format to storage format
type Transformer struct{}

// NewTransformer creates a new transformer
func NewTransformer() *Transformer {
	return &Transformer{}
}

// Transform transforms a metric event for storage
func (t *Transformer) Transform(event *models.MetricEvent) map[string]interface{} {
	// Convert timestamp from Unix nanoseconds to DateTime64
	timestamp := utils.UnixNanoToTime(event.Timestamp)

	return map[string]interface{}{
		"service":             event.Service,
		"environment":         event.Environment,
		"timestamp":           timestamp,
		"http_method":         event.HTTP.Method,
		"http_route":          event.HTTP.Route,
		"http_status_code":    event.HTTP.StatusCode,
		"latency_ms":          event.LatencyMs,
		"is_error":            event.Error.IsError,
		"error_class":         event.Error.ErrorClass,
		"ingestion_timestamp": utils.TimeNowUnixMilli(),
	}
}

// TransformBatch transforms a batch of events
func (t *Transformer) TransformBatch(events []*models.MetricEvent) []map[string]interface{} {
	result := make([]map[string]interface{}, len(events))
	for i, event := range events {
		result[i] = t.Transform(event)
	}
	return result
}
