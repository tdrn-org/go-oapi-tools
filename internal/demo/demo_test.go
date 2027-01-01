//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package demo_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-oapi-tools/internal/demo"
)

func TestClientAndMock(t *testing.T) {
	server := demo.StartMockServer()
	defer server.Stop(t.Context())

	clientHandler := &clientHandler{}
	client, err := demo.NewClient(
		server.APIURL(),
		demo.WithHttpClient(http.DefaultClient),
		demo.WithLogger(slog.Default()),
		demo.WithCheckAPIResponseHandler(clientHandler.CheckAPIResponse),
		demo.WithRequestEditors(clientHandler.RequestEditor))
	require.NoError(t, err)

	// Initial call (success)
	response, err := client.GetUsers(t.Context())
	require.NoError(t, err)
	require.NotNil(t, response)
	require.Equal(t, http.StatusOK, response.StatusCode())
	require.NotNil(t, response.JSON200)
	require.Equal(t, []string{"user1", "user2"}, *response.JSON200)

	// Follow-up calls (ErrAPIFailure)
	response, err = client.GetUsers(t.Context())
	require.ErrorIs(t, err, demo.ErrAPIFailure)
	require.Nil(t, response)

	// Call to stopped server (ErrClientFailure)
	server.Stop(t.Context())
	response, err = client.GetUsers(t.Context())
	require.ErrorIs(t, err, demo.ErrClientFailure)
	require.Nil(t, response)

	require.Equal(t, 1, clientHandler.Retries)
	require.Equal(t, 3, clientHandler.Requests)
}

type clientHandler struct {
	Retries  int
	Requests int
}

func (h *clientHandler) CheckAPIResponse(httpResponse *http.Response, apiResponse any) (bool, error) {
	if httpResponse.StatusCode == http.StatusOK {
		return false, nil
	}
	h.Retries++
	return false, demo.ErrAPIFailure
}

func (h *clientHandler) RequestEditor(ctx context.Context, req *http.Request) error {
	h.Requests++
	return nil
}
