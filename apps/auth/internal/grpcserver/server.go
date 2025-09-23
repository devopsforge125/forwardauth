package grpcserver

import (
    "context"
    "net"
    "net/http"

    corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
    authv3 "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
    typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
    "google.golang.org/grpc"

    "github.com/alibo/envoy-forwardauth/apps/auth/internal/auth"
)

type Server struct {
    authv3.UnimplementedAuthorizationServer
    AcceptToken string
    grpcServer  *grpc.Server
}

func New(acceptToken string, opts ...grpc.ServerOption) *Server {
    s := &Server{AcceptToken: acceptToken}
    s.grpcServer = grpc.NewServer(opts...)
    authv3.RegisterAuthorizationServer(s.grpcServer, s)
    return s
}

func (s *Server) Check(ctx context.Context, req *authv3.CheckRequest) (*authv3.CheckResponse, error) {
    // Map gRPC request to pseudo http.Request fields
    headers := map[string]string{}
    var path, authz string
    if httpReq := req.GetAttributes().GetRequest().GetHttp(); httpReq != nil {
        path = httpReq.GetPath()
        for k, v := range httpReq.GetHeaders() {
            headers[k] = v
            if k == "authorization" || k == "Authorization" {
                authz = v
            }
        }
    }

    // Decision based on path, headers
    fake := &http.Request{Header: http.Header{}, URL: &http.URL{Path: path}}
    if authz != "" {
        fake.Header.Set("Authorization", authz)
    }
    d := auth.Decide(fake, s.AcceptToken)
    if d == auth.Allow {
        return &authv3.CheckResponse{
            Status: &typev3.Status{Code: int32(0)},
            HttpResponse: &authv3.CheckResponse_OkResponse{OkResponse: &authv3.OkHttpResponse{
                Headers: []*corev3.HeaderValueOption{{Header: &corev3.HeaderValue{Key: "x-authz", Value: "allow"}}},
            }},
        }, nil
    }
    return &authv3.CheckResponse{
        Status: &typev3.Status{Code: int32(7)}, // PERMISSION_DENIED
        HttpResponse: &authv3.CheckResponse_DeniedResponse{DeniedResponse: &authv3.DeniedHttpResponse{
            Status: &typev3.HttpStatus{Code: typev3.StatusCode_Forbidden},
            Headers: []*corev3.HeaderValueOption{{Header: &corev3.HeaderValue{Key: "x-authz", Value: "deny"}}},
            Body:    "access denied",
        }},
    }, nil
}

func (s *Server) Serve(l net.Listener) error { return s.grpcServer.Serve(l) }
func (s *Server) Stop()                      { s.grpcServer.GracefulStop() }
