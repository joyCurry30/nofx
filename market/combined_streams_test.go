package market

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestCombinedStreamsClient_BatchSubscribe(t *testing.T) {
	// Create a mock WebSocket server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}

			// Parse subscription message
			var req map[string]interface{}
			if err := json.Unmarshal(msg, &req); err != nil {
				continue
			}

			if req["method"] == "SUBSCRIBE" {
				// Send dummy data for each subscribed stream
				params := req["params"].([]interface{})
				for _, p := range params {
					stream := p.(string)
					resp := map[string]interface{}{
						"stream": stream,
						"data": map[string]interface{}{
							"e": "kline",
							"s": strings.ToUpper(strings.Split(stream, "@")[0]),
							"k": map[string]interface{}{
								"c": "100.0",
							},
						},
					}
					data, _ := json.Marshal(resp)
					conn.WriteMessage(websocket.TextMessage, data)
				}
			}
		}
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	client := NewCombinedStreamsClient(10)
	client.SetURL(wsURL)

	if err := client.Connect(); err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	// Subscribe to a few streams
	symbols := []string{"BTCUSDT", "ETHUSDT"}
	if err := client.BatchSubscribeKlines(symbols, "1m"); err != nil {
		t.Fatalf("Failed to batch subscribe: %v", err)
	}

	// Verify we get data (wait a bit)
	time.Sleep(100 * time.Millisecond)

	// Since we can't easily check internal state without race conditions or exposing more internals,
	// we'll assume if no error occurred and we could subscribe, it's working basic connectivity.
	// For a more robust test, we would add a subscriber and check if it receives data.

	streamName := "btcusdt@kline_1m"
	_ = client.AddSubscriber(streamName, 10)

	// Subscribe again to trigger data flow for this stream (in our mock server logic)
	// Or relies on the previous subscription.
	// Our mock server sends data immediately upon subscription.
	// But AddSubscriber is just adding a channel, it doesn't send subscription to server.
	// The BatchSubscribeKlines sent the subscription.
	// The mock server replies immediately.
	// So we might have missed the message if AddSubscriber is called after BatchSubscribeKlines.

	// Let's do it in order: AddSubscriber -> Subscribe

	streamNameEth := "ethusdt@kline_1m"
	chEth := client.AddSubscriber(streamNameEth, 10)

	// Re-subscribe to trigger mock server response (idempotent in this test)
	if err := client.BatchSubscribeKlines([]string{"ETHUSDT"}, "1m"); err != nil {
		t.Fatalf("Failed to subscribe eth: %v", err)
	}

	select {
	case data := <-chEth:
		if !strings.Contains(string(data), "100.0") {
			t.Errorf("Expected data containing 100.0, got %s", string(data))
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Timeout waiting for message")
	}
}
