package app

import (
	"crypto/tls"
	"github.com/alecthomas/kingpin/v2"
	"github.com/echocat/caretakerd/client"
	"github.com/echocat/caretakerd/keyStore"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
)

func TestStatusCommandReturnsOnSuccess(t *testing.T) {
	ks, err := keyStore.NewKeyStore(true, keyStore.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CTD_PEM", string(ks.PEM()))
	cert, err := tls.X509KeyPair(ks.PEM(), ks.PEM())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/service/php-fpm/status" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte("running"))
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	server.StartTLS()
	defer server.Close()

	config := NewConfigWrapperFor(runtime.GOOS)
	config.explicitSet = true
	if err := config.Instance().RPC.Listen.SetTCP(server.Listener.Addr().String()); err != nil {
		t.Fatal(err)
	}
	app := kingpin.New("caretakerctl", "")
	registerStatusCommand(app, client.NewFactory(config))
	if _, err := app.Parse([]string{"status", "php-fpm"}); err != nil {
		t.Fatal(err)
	}
}
