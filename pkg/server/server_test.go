package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

type mockDispatcher struct {
	lastMethod string
	lastParams []json.RawMessage
	listener   func(string, ...interface{})
}

func (m *mockDispatcher) DispatchRPC(method string, params []json.RawMessage) (interface{}, error) {
	m.lastMethod = method
	m.lastParams = params
	if method == "echo" {
		if len(params) > 0 {
			var str string
			_ = json.Unmarshal(params[0], &str)
			return str, nil
		}
		return "ok", nil
	}
	if method == "fail" {
		return nil, fmt.Errorf("simulated failure")
	}
	return nil, fmt.Errorf("unknown method: %s", method)
}

func (m *mockDispatcher) SetEventListener(l func(eventName string, data ...interface{})) {
	m.listener = l
}

func TestServerHealth(t *testing.T) {
	srv := New(ServerConfig{Host: "127.0.0.1", Port: 8080}, &mockDispatcher{})
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()

	srv.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if resp["status"] != "ok" || resp["app"] != "newscid" {
		t.Errorf("Unexpected health response: %v", resp)
	}
}

func TestServerRPC_Success(t *testing.T) {
	mock := &mockDispatcher{}
	srv := New(ServerConfig{Host: "127.0.0.1", Port: 8080}, mock)

	body := []byte(`{"id": 1, "method": "echo", "params": ["hello world"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/rpc", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", w.Code)
	}

	var resp RPCResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if resp.Error != "" {
		t.Errorf("Expected no error, got: %s", resp.Error)
	}
	if resp.Result != "hello world" {
		t.Errorf("Expected result 'hello world', got: %v", resp.Result)
	}
}

func TestServerRPC_Error(t *testing.T) {
	mock := &mockDispatcher{}
	srv := New(ServerConfig{Host: "127.0.0.1", Port: 8080}, mock)

	body := []byte(`{"id": 2, "method": "fail", "params": []}`)
	req := httptest.NewRequest(http.MethodPost, "/api/rpc", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", w.Code)
	}

	var resp RPCResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if resp.Error != "simulated failure" {
		t.Errorf("Expected error 'simulated failure', got: %s", resp.Error)
	}
}

func TestServerCORS(t *testing.T) {
	srv := New(ServerConfig{Host: "127.0.0.1", Port: 8080}, &mockDispatcher{})
	req := httptest.NewRequest(http.MethodOptions, "/api/rpc", nil)
	w := httptest.NewRecorder()

	srv.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for OPTIONS, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("Expected CORS header *, got: %s", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestServerRPCEdgeCases(t *testing.T) {
	// Method Not Allowed (GET on /api/rpc)
	srv := New(ServerConfig{}, &mockDispatcher{})
	req := httptest.NewRequest(http.MethodGet, "/api/rpc", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Expected 405 Method Not Allowed, got %d", w.Code)
	}

	// Invalid JSON request body
	reqBadJSON := httptest.NewRequest(http.MethodPost, "/api/rpc", bytes.NewReader([]byte("{invalid-json")))
	wBadJSON := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wBadJSON, reqBadJSON)
	if wBadJSON.Code != http.StatusBadRequest {
		t.Fatalf("Expected 400 Bad Request, got %d", wBadJSON.Code)
	}

	// Nil Dispatcher
	srvNil := New(ServerConfig{}, nil)
	reqNil := httptest.NewRequest(http.MethodPost, "/api/rpc", bytes.NewReader([]byte(`{"id": 1, "method": "test"}`)))
	wNil := httptest.NewRecorder()
	srvNil.Handler().ServeHTTP(wNil, reqNil)
	if wNil.Code != http.StatusInternalServerError {
		t.Fatalf("Expected 500 Internal Server Error, got %d", wNil.Code)
	}
}

func TestServerUploadAndEvents(t *testing.T) {
	tmpDir := t.TempDir()
	mock := &mockDispatcher{}
	srv := New(ServerConfig{DataDir: tmpDir}, mock)

	// GET /api/upload should fail (Method Not Allowed)
	reqGetUpload := httptest.NewRequest(http.MethodGet, "/api/upload", nil)
	wGetUpload := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wGetUpload, reqGetUpload)
	if wGetUpload.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Expected 405, got %d", wGetUpload.Code)
	}

	// Broadcast event
	mock.listener("testEvent", "sampleData")

	// Fallback text response when AssetsFS is nil
	reqRoot := httptest.NewRequest(http.MethodGet, "/", nil)
	wRoot := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wRoot, reqRoot)
	if wRoot.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", wRoot.Code)
	}
}

func TestServerLifecycleFileUploadAndSPA(t *testing.T) {
	tmpDir := t.TempDir()
	mock := &mockDispatcher{}

	// Mock SPA files
	mockFS := fstest.MapFS{
		"frontend/dist/index.html": &fstest.MapFile{
			Data: []byte("<html><body>NewScid App</body></html>"),
		},
		"frontend/dist/style.css": &fstest.MapFile{
			Data: []byte("body { background: #000; }"),
		},
	}

	srv := New(ServerConfig{
		Host:     "127.0.0.1",
		Port:     0, // random open port
		DataDir:  tmpDir,
		AssetsFS: mockFS,
	}, mock)

	// Test SPA serving
	reqSPA := httptest.NewRequest(http.MethodGet, "/style.css", nil)
	wSPA := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wSPA, reqSPA)
	if wSPA.Code != http.StatusOK {
		t.Fatalf("Expected 200 for /style.css, got %d", wSPA.Code)
	}

	// Test SPA fallback to index.html
	reqFallback := httptest.NewRequest(http.MethodGet, "/random-route", nil)
	wFallback := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wFallback, reqFallback)
	if wFallback.Code != http.StatusOK && wFallback.Code != http.StatusMovedPermanently {
		t.Fatalf("Expected 200 or 301 fallback for /random-route, got %d", wFallback.Code)
	}

	// Test File Upload
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "test_game.pgn")
	if err != nil {
		t.Fatalf("CreateFormFile error: %v", err)
	}
	_, _ = part.Write([]byte(`[Event "Test"] 1. e4 e5 *`))
	_ = writer.Close()

	reqUpload := httptest.NewRequest(http.MethodPost, "/api/upload", &body)
	reqUpload.Header.Set("Content-Type", writer.FormDataContentType())
	wUpload := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wUpload, reqUpload)
	if wUpload.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for file upload, got %d: %s", wUpload.Code, wUpload.Body.String())
	}

	// Test Server Start & Stop
	go func() {
		_ = srv.Start()
	}()
	time.Sleep(50 * time.Millisecond)

	if srv.Port() == 0 {
		t.Errorf("Expected non-zero listening port")
	}
	if srv.Addr() == "" {
		t.Errorf("Expected non-empty Addr")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Stop(ctx)
}

type nonFlusherWriter struct {
	http.ResponseWriter
}

func TestServerSSEAndEdgeCases(t *testing.T) {
	tmpDir := t.TempDir()
	mock := &mockDispatcher{}
	srv := New(ServerConfig{Port: 9999, DataDir: tmpDir}, mock)

	// Before Start: Port, Addr, Stop
	if srv.Port() != 9999 {
		t.Errorf("Expected Port 9999 before Start, got %d", srv.Port())
	}
	if srv.Addr() != "127.0.0.1:9999" {
		t.Errorf("Expected Addr 127.0.0.1:9999 before Start, got %s", srv.Addr())
	}
	if err := srv.Stop(context.Background()); err != nil {
		t.Errorf("Expected nil Stop error before Start, got %v", err)
	}

	// SSE with non-Flusher ResponseWriter
	reqNonFlush := httptest.NewRequest(http.MethodGet, "/api/events", nil)
	wNonFlush := &nonFlusherWriter{ResponseWriter: httptest.NewRecorder()}
	srv.handleEvents(wNonFlush, reqNonFlush)

	// SSE streaming with active client and broadcastEvent
	ctx, cancel := context.WithCancel(context.Background())
	reqSSE := httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx)
	wSSE := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		srv.Handler().ServeHTTP(wSSE, reqSSE)
		close(done)
	}()

	time.Sleep(25 * time.Millisecond)
	mock.listener("gameUpdated", map[string]int{"ply": 10})
	// Also test unmarshalable broadcast payload (channel)
	mock.listener("badPayload", make(chan int))
	time.Sleep(25 * time.Millisecond)
	cancel()
	<-done

	if !bytes.Contains(wSSE.Body.Bytes(), []byte("event: connected")) || !bytes.Contains(wSSE.Body.Bytes(), []byte("gameUpdated")) {
		t.Errorf("Expected SSE events in body, got: %s", wSSE.Body.String())
	}

	// Upload error cases: invalid multipart form & missing 'file' field
	reqBadForm := httptest.NewRequest(http.MethodPost, "/api/upload", bytes.NewReader([]byte("not-multipart")))
	reqBadForm.Header.Set("Content-Type", "multipart/form-data; boundary=xyz")
	wBadForm := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wBadForm, reqBadForm)
	if wBadForm.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for invalid multipart form, got %d", wBadForm.Code)
	}

	var emptyForm bytes.Buffer
	mw := multipart.NewWriter(&emptyForm)
	_ = mw.WriteField("other", "val")
	_ = mw.Close()
	reqNoFile := httptest.NewRequest(http.MethodPost, "/api/upload", &emptyForm)
	reqNoFile.Header.Set("Content-Type", mw.FormDataContentType())
	wNoFile := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wNoFile, reqNoFile)
	if wNoFile.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for missing file field, got %d", wNoFile.Code)
	}

	// SPA 404 when no index.html exists in AssetsFS
	emptyFS := fstest.MapFS{}
	srvEmptyFS := New(ServerConfig{AssetsFS: emptyFS}, nil)
	req404 := httptest.NewRequest(http.MethodGet, "/missing.js", nil)
	w404 := httptest.NewRecorder()
	srvEmptyFS.Handler().ServeHTTP(w404, req404)
	if w404.Code != http.StatusNotFound {
		t.Errorf("Expected 404 when index.html missing, got %d", w404.Code)
	}

	// Root request on SPA
	rootFS := fstest.MapFS{
		"frontend/dist/index.html": &fstest.MapFile{Data: []byte("root index")},
	}
	srvRootFS := New(ServerConfig{AssetsFS: rootFS}, nil)
	reqRoot := httptest.NewRequest(http.MethodGet, "/", nil)
	wRoot := httptest.NewRecorder()
	srvRootFS.Handler().ServeHTTP(wRoot, reqRoot)
	if wRoot.Code != http.StatusOK && wRoot.Code != http.StatusMovedPermanently {
		t.Errorf("Expected 200 or 301 for root index.html, got %d", wRoot.Code)
	}
}

func TestServerSecurityHardening(t *testing.T) {
	srv := New(ServerConfig{DataDir: t.TempDir()}, &mockDispatcher{})

	// Security headers present on responses
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("expected X-Content-Type-Options=nosniff, got %q", got)
	}
	if got := w.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("expected X-Frame-Options=SAMEORIGIN, got %q", got)
	}
	if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("expected Referrer-Policy=no-referrer, got %q", got)
	}

	// Oversized RPC body rejected with 400
	bigBody := bytes.Repeat([]byte("a"), (16<<20)+16)
	reqBig := httptest.NewRequest(http.MethodPost, "/api/rpc", bytes.NewReader(bigBody))
	wBig := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wBig, reqBig)
	if wBig.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for oversized RPC body, got %d", wBig.Code)
	}

	// Traversal/dot upload filenames rejected with 400
	for _, badName := range []string{"..", "."} {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, err := mw.CreateFormFile("file", badName)
		if err != nil {
			t.Fatalf("CreateFormFile(%q): %v", badName, err)
		}
		_, _ = fw.Write([]byte("1. e4 e5"))
		_ = mw.Close()

		reqUp := httptest.NewRequest(http.MethodPost, "/api/upload", &buf)
		reqUp.Header.Set("Content-Type", mw.FormDataContentType())
		wUp := httptest.NewRecorder()
		srv.Handler().ServeHTTP(wUp, reqUp)
		if wUp.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for invalid upload filename %q, got %d", badName, wUp.Code)
		}
	}
}



