package admission

import (
	"context"
	"crypto/tls"
	"net/http"

	"github.com/samber/mo"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"sigs.k8s.io/controller-runtime/pkg/certwatcher"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

var (
	scheme = runtime.NewScheme()
	codecs = serializer.NewCodecFactory(scheme)
)

const (
	DefaultAdmissionWebhookCertPath = "/admission-webhook/tls.crt"
	DefaultAdmissionWebhookKeyPath  = "/admission-webhook/tls.key"
)

type Server struct {
	s           *http.Server
	certWatcher mo.Option[*certwatcher.CertWatcher]
}

func MakeTLSServer(config managercfg.AdmissionServerConfig, handler http.Handler) (*Server, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Start starts the admission server and blocks until the context is done.
func (s *Server) Start(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

//nolint:contextcheck

func (s *Server) setupTLSConfig(sc managercfg.AdmissionServerConfig) (*tls.Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// the caller provided certificates via the ENV (certwatcher can't be used here)

// the caller provided explicit file paths to the certs, enable certwatcher for these paths

// the caller provided no certificate configuration, assume the default paths and enable certwatcher for them

// If we have a watcher, we need to keep it to run it later in Start() method.
