package pritunl

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const routesResponse = `[
  {
    "id": "31302e302e302e302f38",
    "server": "5f0c1d2e3a4b5c6d7e8f9a0b",
    "network": "10.0.0.0/8",
    "comment": "office",
    "metric": null,
    "nat": true,
    "nat_interface": "eth0",
    "nat_netmap": null,
    "advertise": false,
    "advertise_resource": null,
    "vpc_region": null,
    "vpc_id": null,
    "net_gateway": false,
    "virtual_network": false,
    "network_link": false,
    "server_link": false,
    "link_virtual_network": false
  },
  {
    "id": "3139322e3136382e3233352e302f3234",
    "server": "5f0c1d2e3a4b5c6d7e8f9a0b",
    "network": "192.168.235.0/24",
    "comment": null,
    "metric": null,
    "nat": false,
    "nat_interface": null,
    "nat_netmap": null,
    "advertise": null,
    "advertise_resource": null,
    "vpc_region": null,
    "vpc_id": null,
    "net_gateway": false,
    "virtual_network": true,
    "network_link": false,
    "server_link": false,
    "link_virtual_network": false
  },
  {
    "id": "3139322e3136382e3233362e302f3234",
    "server": "5f0c1d2e3a4b5c6d7e8f9a0b",
    "network": "192.168.236.0/24",
    "comment": null,
    "metric": null,
    "nat": false,
    "nat_interface": null,
    "nat_netmap": null,
    "advertise": null,
    "advertise_resource": null,
    "vpc_region": null,
    "vpc_id": null,
    "net_gateway": false,
    "virtual_network": true,
    "wg_network": true,
    "network_link": false,
    "server_link": false,
    "link_virtual_network": false
  }
]`

func TestGetRoutesByServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/server/5f0c1d2e3a4b5c6d7e8f9a0b/route" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(routesResponse))
	}))
	defer server.Close()

	c := NewClient(server.URL, "token", "secret", false)

	routes, err := c.GetRoutesByServer("5f0c1d2e3a4b5c6d7e8f9a0b")
	if err != nil {
		t.Fatalf("GetRoutesByServer returned error: %s", err)
	}

	if len(routes) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(routes))
	}

	if routes[0].Network != "10.0.0.0/8" || routes[0].Comment != "office" || routes[0].NatInterface != "eth0" {
		t.Errorf("unexpected route data: %+v", routes[0])
	}
	if !routes[1].VirtualNetwork || routes[1].WgNetwork {
		t.Errorf("expected virtual network route, got %+v", routes[1])
	}
	if !routes[2].VirtualNetwork || !routes[2].WgNetwork {
		t.Errorf("expected WireGuard virtual network route, got %+v", routes[2])
	}
}

func TestRouteMarshalOmitsReadOnlyFields(t *testing.T) {
	route := ConvertMapToRoute(map[string]interface{}{
		"network":     "10.0.0.0/8",
		"comment":     "office",
		"nat":         true,
		"net_gateway": false,
	})

	data, err := json.Marshal(route)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %s", err)
	}

	for _, field := range []string{"metric", "wg_network", "virtual_network"} {
		if strings.Contains(string(data), `"`+field+`"`) {
			t.Errorf("expected %q to be omitted, got %s", field, data)
		}
	}
}
