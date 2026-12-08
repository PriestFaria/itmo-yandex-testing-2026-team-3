package system

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const ordersFixture = `[
	{"order_id":"1","order_total":3000,"weight_g":7000,"delivery_address":"X-local","items":[{"status":"STANDARD"}]},
	{"order_id":"2","order_total":8000,"weight_g":10000,"delivery_address":"X-regional","items":[{"status":"STANDARD"}]},
	{"order_id":"3","order_total":4000,"weight_g":35000,"delivery_address":"X-regional","items":[{"status":"STANDARD"}]},
	{"order_id":"4","order_total":6000,"weight_g":4000,"delivery_address":"X-regional","items":[{"status":"AVAILABLE"},{"status":"PICKUP_ONLY"}]}
]`

const geoFixture = `{
	"X-local": "LOCAL",
	"X-regional": "REGIONAL"
}`

func TestDeliverySystemScenarios(t *testing.T) {
	root := repoRoot(t)
	binary := buildDelivery(t, root)
	baseURL := startServer(t, binary)

	tests := []struct {
		name     string
		orderID  string
		wantJSON string
	}{
		{
			name:     "S1_paid_delivery",
			orderID:  "1",
			wantJSON: `{"order_id":"1","zone":"LOCAL","weight_g":7000,"delivery_cost":400}`,
		},
		{
			name:     "S2_free_delivery",
			orderID:  "2",
			wantJSON: `{"order_id":"2","zone":"REGIONAL","weight_g":10000,"delivery_cost":0}`,
		},
		{
			name:     "S3_overweight_refusal",
			orderID:  "3",
			wantJSON: `{"order_id":"3","zone":"REGIONAL","weight_g":35000,"reason_code":"OVERWEIGHT","reason":"превышение веса"}`,
		},
		{
			name:     "S4_pickup_only_refusal",
			orderID:  "4",
			wantJSON: `{"order_id":"4","zone":"REGIONAL","weight_g":4000,"reason_code":"PICKUP_ONLY","reason":"есть товар PICKUP_ONLY"}`,
		},
	}

	client := &http.Client{Timeout: 5 * time.Second}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := client.Get(baseURL + "/orders/" + tt.orderID + "/delivery-quote")
			if err != nil {
				t.Fatalf("запрос цитаты: %v", err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatalf("чтение ответа: %v", err)
			}
			if response.StatusCode != http.StatusOK {
				t.Fatalf("HTTP %d, ожидается 200, ответ: %s", response.StatusCode, body)
			}

			var got, want map[string]any
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatalf("невалидный ответ %q: %v", body, err)
			}
			if err := json.Unmarshal([]byte(tt.wantJSON), &want); err != nil {
				t.Fatalf("невалидный эталон %q: %v", tt.wantJSON, err)
			}
			if !maps.Equal(got, want) {
				t.Errorf("ответ: %s, ожидается: %s", body, tt.wantJSON)
			}
		})
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("определение рабочей директории: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("корень репозитория с go.mod не найден")
		}
		dir = parent
	}
}

func buildDelivery(t *testing.T, root string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "delivery")
	build := exec.Command("go", "build", "-o", binary, "./cmd/delivery")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("сборка ./cmd/delivery: %v, вывод: %s", err, output)
	}
	return binary
}

func startServer(t *testing.T, binary string) string {
	t.Helper()
	dir := t.TempDir()
	ordersPath := filepath.Join(dir, "orders.json")
	if err := os.WriteFile(ordersPath, []byte(ordersFixture), 0o644); err != nil {
		t.Fatalf("запись временного файла заказов: %v", err)
	}
	geoPath := filepath.Join(dir, "geo.json")
	if err := os.WriteFile(geoPath, []byte(geoFixture), 0o644); err != nil {
		t.Fatalf("запись временного файла Geo: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("выбор свободного порта: %v", err)
	}
	baseURL := "http://" + listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("освобождение порта: %v", err)
	}

	var output bytes.Buffer
	server := exec.Command(binary,
		"-listen", listener.Addr().String(),
		"-orders", ordersPath,
		"-geo-fixture", geoPath,
	)
	server.Stdout, server.Stderr = &output, &output
	if err := server.Start(); err != nil {
		t.Fatalf("запуск сервиса: %v", err)
	}
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_, _ = server.Process.Wait()
	})

	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(10 * time.Second)
	for {
		response, err := client.Get(baseURL + "/orders/1/delivery-quote")
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return baseURL
			}
		}
		if server.ProcessState != nil {
			t.Fatalf("сервис завершился до готовности, вывод: %s", output.String())
		}
		if time.Now().After(deadline) {
			t.Fatalf("сервис не готов за 10 с, вывод: %s", output.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
}
