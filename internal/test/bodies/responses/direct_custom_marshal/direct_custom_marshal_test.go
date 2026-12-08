package responsesdirectcustommarshal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oapi-codegen/oapi-codegen/v2/internal/test/bodies/responses/direct_custom_marshal/custom"
)

type server struct{}

func (server) GetEvent(context.Context, GetEventRequestObject) (GetEventResponseObject, error) {
	return GetEvent200JSONResponse(custom.Event{Name: "launch"}), nil
}

func (server) GetTime(context.Context, GetTimeRequestObject) (GetTimeResponseObject, error) {
	return GetTime200JSONResponse(time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC)), nil
}

func get(t *testing.T, path string) string {
	t.Helper()
	h := HandlerFromMux(NewStrictHandler(server{}, nil), http.NewServeMux())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	require.Equal(t, http.StatusOK, rec.Code)
	return rec.Body.String()
}

// The envelope is a defined type, so it must not hide the MarshalJSON of the
// type it wraps (a v2.8.2 -> v2.9.0 regression).
func TestDirectResponseUsesCustomMarshalJSON(t *testing.T) {
	assert.JSONEq(t, `{"kind":"custom","name":"launch"}`, get(t, "/event"))
}

func TestDirectResponseUsesTimeMarshalJSON(t *testing.T) {
	assert.JSONEq(t, `"2026-12-05T01:02:03Z"`, get(t, "/time"))
}
