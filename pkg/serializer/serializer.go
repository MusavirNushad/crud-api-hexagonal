package serializer

import (
	"encoding/json"
	"net/http"
)


func Read(r *http.Request, data any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(data)
}

func Write(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if s, ok := data.(string); ok {
		_, err := w.Write([]byte(s))
		if err != nil {
			return err
		}
		return nil
	}

	return json.NewEncoder(w).Encode(data)
}