package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"

	"github.com/wtasg/os-browser/src/server/filesystem"
)

const (
	codeInvalidPath      = "invalid_path"
	codePermissionDenied = "permission_denied"
	codeNotFound         = "not_found"
	codeTooLarge         = "too_large"
	codeUnsupported      = "unsupported"
	codeUnavailable      = "unavailable"
	codeInternal         = "internal"
	codeBadRequest       = "bad_request"
)

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Path    string `json:"path,omitempty"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

var errBadRequest = errors.New("bad request")
var errStoreUnavailable = errors.New("storage unavailable")

// mapError converts a provider/OS error into a structured API error. The
// path field is attached by the handler, which knows the logical path.
func mapError(err error) (ErrorBody, int) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return ErrorBody{Code: codeNotFound, Message: "Not found"}, http.StatusNotFound
	case errors.Is(err, os.ErrPermission):
		return ErrorBody{Code: codePermissionDenied, Message: "Permission denied"}, http.StatusForbidden
	case errors.Is(err, filesystem.ErrInvalidPath), errors.Is(err, filesystem.ErrOutsideRoot):
		return ErrorBody{Code: codeInvalidPath, Message: err.Error()}, http.StatusBadRequest
	case errors.Is(err, filesystem.ErrNotDirectory), errors.Is(err, filesystem.ErrNotFile):
		return ErrorBody{Code: codeBadRequest, Message: err.Error()}, http.StatusBadRequest
	case errors.Is(err, filesystem.ErrUnsupportedOperation):
		return ErrorBody{Code: codeUnsupported, Message: err.Error()}, http.StatusNotImplemented
	case errors.Is(err, errBadRequest):
		return ErrorBody{Code: codeBadRequest, Message: err.Error()}, http.StatusBadRequest
	case errors.Is(err, errStoreUnavailable):
		return ErrorBody{Code: codeUnavailable, Message: err.Error()}, http.StatusServiceUnavailable
	default:
		return ErrorBody{Code: codeInternal, Message: "Internal error"}, http.StatusInternalServerError
	}
}

func writeError(w http.ResponseWriter, path string, err error) {
	body, status := mapError(err)
	if path != "" && body.Path == "" {
		body.Path = path
	}
	writeJSON(w, status, ErrorResponse{Error: body})
}

func writeBadRequest(w http.ResponseWriter, path, message string) {
	body, status := mapError(errBadRequest)
	_ = status
	body.Message = message
	if path != "" {
		body.Path = path
	}
	writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: body})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
