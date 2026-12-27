package action

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type failingAuthenticator struct{}

func (failingAuthenticator) Validate(context.Context, string) (string, error) {
	return "", errors.New("auth server unreachable")
}

func TestGoogleFulfillmentHandlerDoesNotLogToken(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	svc := NewService(zap.New(core), failingAuthenticator{}, &testProvider{}, nil)

	req := httptest.NewRequest(http.MethodPost, GoogleFulfillmentPath, bytes.NewBufferString("{}"))
	req.Header.Set("content-type", "application/json")
	req.Header.Set("authorization", "Bearer secret-token")

	rr := httptest.NewRecorder()
	svc.GoogleFulfillmentHandler(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.Equal(t, 1, logs.FilterMessage("error validating token").Len())
	for _, entry := range logs.All() {
		assert.NotContains(t, fmt.Sprint(entry.Message, entry.ContextMap()), "secret-token")
	}
}
