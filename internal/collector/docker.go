package collector

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Never use the Docker CLI, a remote context, a proxy or a redirected endpoint.
func (r report) docker() {
	socket := "/var/run/docker.sock"
	if _, err := os.Stat(socket); err != nil {
		if home, err := os.UserHomeDir(); err == nil {
			socket = filepath.Join(home, ".docker/run/docker.sock")
		}
	}
	client := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}}
	defer client.CloseIdleConnections()
	for _, area := range []string{"images", "containers"} {
		req, _ := http.NewRequestWithContext(r.ctx, "GET", "http://localhost/"+area+"/json?all=1", nil)
		resp, err := client.Do(req)
		if err != nil {
			r.record(area, "Docker socket", nil, "socket_unavailable")
			continue
		}
		var rows []struct{ ImageID, State, ID string }
		err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&rows)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			r.record(area, "Docker socket", nil, "invalid_response")
			continue
		}
		var items []item
		for _, row := range rows {
			id := row.ID
			if area == "containers" {
				id = row.ImageID
			}
			if len(id) > 19 {
				id = id[:19]
			}
			items = append(items, item{Name: id, Value: row.State})
		}
		r.record(area, "Docker socket", items, "")
	}
}
