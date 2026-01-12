package rabbitmq

import "errors"

func HandleMessage(body []byte) error {
	// simulate error
	return errors.New("temporary error")
}
