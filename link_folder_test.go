package proton_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/rclone/go-proton-api"
	"github.com/stretchr/testify/require"
)

// TestListChildren_PagesDoNotAlias checks that links returned from earlier
// pages keep their own FileProperties after later pages are decoded.
func TestListChildren_PagesDoNotAlias(t *testing.T) {
	const pageSize = 150

	// Two full pages, a short page, then an empty page to end the listing.
	pageLens := []int{pageSize, pageSize, 6, 0}

	type fileProperties struct {
		ContentKeyPacket          string
		ContentKeyPacketSignature string
	}

	type link struct {
		LinkID         string
		Type           int
		FileProperties *fileProperties
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, err := strconv.Atoi(r.URL.Query().Get("Page"))
		if err != nil || page >= len(pageLens) {
			http.Error(w, "bad page", http.StatusBadRequest)
			return
		}

		links := make([]link, 0, pageLens[page])

		for i := 0; i < pageLens[page]; i++ {
			id := fmt.Sprintf("p%d-%d", page, i)

			links = append(links, link{
				LinkID: id,
				Type:   int(proton.LinkTypeFile),
				FileProperties: &fileProperties{
					ContentKeyPacket:          "ckp-" + id,
					ContentKeyPacketSignature: "sig-" + id,
				},
			})
		}

		w.Header().Set("Content-Type", "application/json")

		_ = json.NewEncoder(w).Encode(map[string]any{
			"Code":  proton.SuccessCode,
			"Links": links,
		})
	}))
	defer srv.Close()

	m := proton.New(proton.WithHostURL(srv.URL))
	defer m.Close()

	c := m.NewClient("uid", "acc", "ref")
	defer c.Close()

	links, err := c.ListChildren(context.Background(), "share", "folder", false)
	require.NoError(t, err)
	require.Len(t, links, pageSize*2+6)

	for _, l := range links {
		require.NotNil(t, l.FileProperties, l.LinkID)
		require.Equal(t, "ckp-"+l.LinkID, l.FileProperties.ContentKeyPacket, "link %s has another link's content key packet", l.LinkID)
		require.Equal(t, "sig-"+l.LinkID, l.FileProperties.ContentKeyPacketSignature, "link %s has another link's signature", l.LinkID)
	}
}
