package routes

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakePinger struct{ err error }

func (p fakePinger) PingContext(context.Context) error { return p.err }

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		path   string
		err    error
		status int
	}{
		{"/health/live", errors.New("offline"), http.StatusOK},
		{"/health/ready", nil, http.StatusOK},
		{"/health/ready", errors.New("offline"), http.StatusServiceUnavailable},
	} {
		response := httptest.NewRecorder()
		New(fakePinger{tc.err}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if response.Code != tc.status {
			t.Errorf("%s: got %d, want %d", tc.path, response.Code, tc.status)
		}
	}
}
