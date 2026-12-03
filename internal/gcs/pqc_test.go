package gcs

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The client relies on Go's TLS defaults, which offer the X25519MLKEM768
// hybrid group first. A custom TLSClientConfig replaces those defaults, and
// CurvePreferences without tls.X25519MLKEM768 drops ML-KEM silently.
func TestPQCSafeTransportUsesDefaultTLSConfig(t *testing.T) {
	transport := New(t.TempDir()).HTTP.Transport
	tr, ok := transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T, want *http.Transport", transport)
	}
	if tr.TLSClientConfig != nil {
		t.Fatal("gcs transport sets TLSClientConfig; keep Go defaults or include tls.X25519MLKEM768 in CurvePreferences and update this test")
	}
}

// Catches a downgrade from the go.mod go directive or GODEBUG=tlsmlkem=0.
func TestPQCDefaultTLSNegotiatesMLKEM(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	conn, err := tls.Dial("tcp", srv.Listener.Addr().String(), &tls.Config{RootCAs: pool, ServerName: "example.com"})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if got := conn.ConnectionState().CurveID; got != tls.X25519MLKEM768 {
		t.Fatalf("negotiated key exchange %v, want X25519MLKEM768", got)
	}
}
