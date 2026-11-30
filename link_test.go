package proton_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"

	"github.com/rclone/go-proton-api"
	"github.com/stretchr/testify/require"
)

// failingTransport fails every request without producing an HTTP response,
// the way a dropped connection or refused dial does.
type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
}

func newNoResponseClient(t *testing.T) *proton.Client {
	t.Helper()

	m := proton.New(
		proton.WithHostURL("http://proton.invalid"),
		proton.WithTransport(failingTransport{}),
		proton.WithRetryCount(0),
	)
	t.Cleanup(m.Close)

	c := m.NewClient("uid", "acc", "ref")
	t.Cleanup(c.Close)

	return c
}

func TestCreateFile_NoResponse(t *testing.T) {
	c := newNoResponseClient(t)

	require.NotPanics(t, func() {
		_, err := c.CreateFile(context.Background(), "shareID", proton.CreateFileReq{})
		require.Error(t, err)
	})
}

func TestCreateFolder_NoResponse(t *testing.T) {
	c := newNoResponseClient(t)

	require.NotPanics(t, func() {
		_, err := c.CreateFolder(context.Background(), "shareID", proton.CreateFolderReq{})
		require.Error(t, err)
	})
}

func TestCreateFile_CancelledContext(t *testing.T) {
	c := newNoResponseClient(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.NotPanics(t, func() {
		_, err := c.CreateFile(ctx, "shareID", proton.CreateFileReq{})
		require.Error(t, err)
	})
}
