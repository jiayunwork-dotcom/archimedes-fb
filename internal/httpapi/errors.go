package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func ErrorBody(err error) []byte {
	raw, _ := json.Marshal(map[string]string{"error": err.Error()})
	return append(raw, '\n')
}

func ParseErrorJSON(raw []byte) (string, error) {
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", err
	}
	msg, ok := m["error"]
	if !ok || msg == "" {
		return "", fmt.Errorf("error field missing")
	}
	return msg, nil
}

func MethodNotAllowed(method, allow string) error {
	return fmt.Errorf("%s only", allow)
}

func ReadLimited(r io.Reader, n int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, n))
}

func JSONRequest(method, path string, body any) (*http.Request, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(method, path, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func ServeJSON(h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	req, err := JSONRequest(method, path, body)
	if err != nil {
		rec := httptest.NewRecorder()
		rec.WriteHeader(http.StatusInternalServerError)
		_, _ = rec.Write(ErrorBody(err))
		return rec
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func HasErrorPrefix(raw []byte, needle string) bool {
	msg, err := ParseErrorJSON(raw)
	if err != nil {
		return false
	}
	return strings.Contains(msg, needle)
}
