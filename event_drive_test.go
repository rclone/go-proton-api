package proton_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rclone/go-proton-api"
	"github.com/stretchr/testify/require"
)

// driveEventPages serves three pages of drive events, starting at "e0", and
// records which event IDs were requested.
func driveEventPages(t *testing.T, prefix string, requested *[]string) *httptest.Server {
	pages := map[string]string{
		"e0": `{"Code":1000,"EventID":"e1","Events":[{"EventID":"a","EventType":1,"Link":{"LinkID":"l1"}}],"More":1,"Refresh":0}`,
		"e1": `{"Code":1000,"EventID":"e2","Events":[{"EventID":"b","EventType":2,"Link":{"LinkID":"l2"}}],"More":1,"Refresh":1}`,
		"e2": `{"Code":1000,"EventID":"e3","Events":[{"EventID":"c","EventType":0,"Link":{"LinkID":"l3"}}],"More":0,"Refresh":0}`,
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutPrefix(r.URL.Path, prefix)
		page, known := pages[id]
		if !ok || !known || len(*requested) > len(pages) {
			http.Error(w, fmt.Sprintf("unexpected request %s", r.URL.Path), http.StatusNotFound)
			return
		}
		*requested = append(*requested, id)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(page))
	}))
}

func TestDriveEventPaging(t *testing.T) {
	for _, tc := range []struct {
		name   string
		prefix string
		get    func(c *proton.Client) (proton.DriveEvent, error)
	}{
		{"volume", "/drive/volumes/vol/events/", func(c *proton.Client) (proton.DriveEvent, error) {
			return c.GetVolumeEvent(context.Background(), "vol", "e0")
		}},
		{"share", "/drive/shares/share/events/", func(c *proton.Client) (proton.DriveEvent, error) {
			return c.GetShareEvent(context.Background(), "share", "e0")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requested []string
			ts := driveEventPages(t, tc.prefix, &requested)
			defer ts.Close()

			m := proton.New(proton.WithHostURL(ts.URL), proton.WithRetryCount(0))
			c := m.NewClient("uid", "acc", "ref")
			defer c.Close()

			event, err := tc.get(c)
			require.NoError(t, err)
			require.Equal(t, []string{"e0", "e1", "e2"}, requested, "each page is requested once, after the previous one")
			require.Equal(t, "e3", event.EventID, "the next poll starts after the last page")
			require.True(t, bool(event.Refresh), "a refresh on any page is kept")
			require.Len(t, event.Events, 3)
			require.Equal(t, "l1", event.Events[0].Link.LinkID)
			require.Equal(t, "l3", event.Events[2].Link.LinkID)
		})
	}
}
