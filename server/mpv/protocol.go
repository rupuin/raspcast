package mpv

import (
	"encoding/json"
	"fmt"
)

// message is a decoded inbound mpv event or reply.
type message struct {
	Event     string          `json:"event"`      // empty for replies
	Name      string          `json:"name"`       // property changes
	Data      json.RawMessage `json:"data"`       // missing when unavailable
	Reason    string          `json:"reason"`     // end-file
	FileError string          `json:"file_error"` // end-file
	Error     string          `json:"error"`      // replies
	RequestID int64           `json:"request_id"` // replies
}

// request is a command sent to mpv.
type request struct {
	Command   []any `json:"command"`
	RequestID int64 `json:"request_id,omitempty"`
}

// decodeMessage decodes a message received from mpv.
func decodeMessage(payload []byte) (message, error) {
	var msg message
	if err := json.Unmarshal(payload, &msg); err != nil {
		return message{}, fmt.Errorf("decode mpv message: %w", err)
	}

	return msg, nil
}
