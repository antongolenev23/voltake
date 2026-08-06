package message

import (
	"fmt"

	"github.com/rabbitmq/amqp091-go"
)

const RequestIDHeader = "request_id"

func GetRequestID(msg amqp091.Delivery) (string, error) {
	value, ok := msg.Headers[RequestIDHeader]
	if !ok {
		return "", fmt.Errorf("request id header not found")
	}

	requestID, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("request id has invalid type")
	}

	return requestID, nil
}
