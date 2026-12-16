package tenderduty

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// An endpoint that accepts connections but never answers must not stop newRpc from using the next one.
func TestNewRpcSkipsUnresponsiveEndpoint(t *testing.T) {
	previous := endpointTimeout
	endpointTimeout = 500 * time.Millisecond
	t.Cleanup(func() { endpointTimeout = previous })

	// the kernel completes the handshake, but nothing ever reads the request
	unresponsive, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = unresponsive.Close() })

	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"jsonrpc":"2.0","id":-1,"result":{"node_info":{"network":"test-1"},"sync_info":{"catching_up":false}}}`)
	}))
	t.Cleanup(healthy.Close)

	cc := &ChainConfig{
		name:    "test",
		ChainId: "test-1",
		valInfo: &ValInfo{},
		Nodes: []*NodeConfig{
			{Url: "http://" + unresponsive.Addr().String()},
			{Url: healthy.URL},
		},
	}

	if err := cc.newRpc(); err != nil {
		t.Fatalf("expected the healthy endpoint to be used, got: %v", err)
	}
	if !cc.Nodes[0].down {
		t.Error("unresponsive endpoint should be marked down")
	}
	if cc.Nodes[1].down {
		t.Error("healthy endpoint should not be marked down")
	}
	if cc.noNodes {
		t.Error("noNodes should be false when an endpoint works")
	}
}
