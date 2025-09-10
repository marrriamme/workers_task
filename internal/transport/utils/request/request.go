package request

import (
	"encoding/json"
	"io"
	"net/http"
	"queue-worker/internal/models/errs"
)

func ParseData(r *http.Request, request any) error {
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return errs.ErrReadRequestData
	}

	if err = json.Unmarshal(body, request); err != nil {
		return errs.ErrParseRequestData
	}

	return nil
}
