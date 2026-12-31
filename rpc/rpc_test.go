package rpc

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"github.com/echocat/caretakerd/access"
	"github.com/echocat/caretakerd/control"
	"github.com/echocat/caretakerd/keyStore"
	"github.com/echocat/caretakerd/service"
	. "gopkg.in/check.v1"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test(t *testing.T) {
	TestingT(t)
}

type RPCTest struct{}

func init() {
	Suite(&RPCTest{})
}

type statusTestDaemon struct {
	Caretakerd
	Execution
	ctl     *control.Control
	started bool
}

func (d *statusTestDaemon) Control() *control.Control {
	return d.ctl
}

func (*statusTestDaemon) Services() *service.Services {
	return &service.Services{"php-fpm": {}}
}

func (*statusTestDaemon) GetFor(*service.Service) (*service.Execution, bool) {
	return nil, false
}

func (d *statusTestDaemon) Start(*service.Service) error {
	d.started = true
	return nil
}

func (s *RPCTest) TestServiceStatusRoutes(c *C) {
	ks, err := keyStore.NewKeyStore(true, keyStore.NewConfig())
	c.Assert(err, IsNil)
	ctl, err := control.NewControl(control.Config{Access: access.NewTrustedConfig(access.ReadWrite)}, ks)
	c.Assert(err, IsNil)
	daemon := &statusTestDaemon{ctl: ctl}
	handler := NewRPC(Config{}, daemon, daemon, nil).newHandler()

	request := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://caretakerd/service/php-fpm/"+path, nil)
		req.TLS.PeerCertificates = []*x509.Certificate{{Subject: pkix.Name{CommonName: "caretakerctl"}}}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}

	for _, path := range []string{"status", "state"} {
		response := request(http.MethodGet, path)
		c.Check(response.Code, Equals, http.StatusOK, Commentf("GET /%s", path))
		c.Check(response.Body.String(), Equals, "down", Commentf("GET /%s", path))
	}

	response := request(http.MethodPost, "status")
	c.Check(response.Code, Equals, http.StatusMethodNotAllowed)
	c.Check(daemon.started, Equals, false)
}
