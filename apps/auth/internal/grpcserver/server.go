package grpcserver

import (
    "context"
    "net"
    "net/http"
    "net/url"
    "strings"

    corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
    authv3 "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
    typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
    statuspb "google.golang.org/genproto/googleapis/rpc/status"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"

    "github.com/alibo/envoy-forwardauth/apps/auth/internal/auth"
    logx "github.com/alibo/envoy-forwardauth/apps/auth/internal/logging"
)

type Server struct {
    authv3.UnimplementedAuthorizationServer
    AcceptToken string
    grpcServer  *grpc.Server
    DenyStatus  int
}

func New(acceptToken string, denyStatus int, opts ...grpc.ServerOption) *Server {
    s := &Server{AcceptToken: acceptToken, DenyStatus: denyStatus}
    s.grpcServer = grpc.NewServer(opts...)
    authv3.RegisterAuthorizationServer(s.grpcServer, s)
    return s
}

func (s *Server) Check(ctx context.Context, req *authv3.CheckRequest) (*authv3.CheckResponse, error) {
    // Map gRPC request to pseudo http.Request fields
    headers := map[string]string{}
    var path, rawQuery, authz string
    if httpReq := req.GetAttributes().GetRequest().GetHttp(); httpReq != nil {
        p := httpReq.GetPath()
        // Split query if envoy included it in path
        if i := strings.IndexByte(p, '?'); i >= 0 {
            path, rawQuery = p[:i], p[i+1:]
        } else {
            path = p
        }
        for k, v := range httpReq.GetHeaders() {
            headers[k] = v
            if k == "authorization" || k == "Authorization" {
                authz = v
            }
        }
    }

    // Decision based on path, headers
    fake := &http.Request{Header: http.Header{}, URL: &url.URL{Path: path, RawQuery: rawQuery}}
    if authz != "" {
        fake.Header.Set("Authorization", authz)
    }
    d := auth.Decide(fake, s.AcceptToken)
    if d == auth.Allow {
        logx.L.Info("ext_authz", "component", "auth-grpc", "decision", "allow", "path", path, "query", rawQuery)
        return &authv3.CheckResponse{
            Status: &statuspb.Status{Code: int32(codes.OK)},
            HttpResponse: &authv3.CheckResponse_OkResponse{OkResponse: &authv3.OkHttpResponse{
                Headers: []*corev3.HeaderValueOption{{Header: &corev3.HeaderValue{Key: "x-authz", Value: "allow"}}},
            }},
        }, nil
    }
    logx.L.Info("ext_authz", "component", "auth-grpc", "decision", "deny", "path", path, "query", rawQuery)
    // Map configured deny status to Envoy enum
    var sc typev3.StatusCode
    if s.DenyStatus == http.StatusUnauthorized {
        sc = typev3.StatusCode_Unauthorized
    } else {
        sc = typev3.StatusCode_Forbidden
    }
    return &authv3.CheckResponse{
        Status: &statuspb.Status{Code: int32(codes.PermissionDenied)},
        HttpResponse: &authv3.CheckResponse_DeniedResponse{DeniedResponse: &authv3.DeniedHttpResponse{
            Status: &typev3.HttpStatus{Code: sc},
            Headers: []*corev3.HeaderValueOption{{Header: &corev3.HeaderValue{Key: "x-authz", Value: "deny"}}},
            Body:    "access denied",
        }},
    }, nil
}

func (s *Server) Serve(l net.Listener) error { return s.grpcServer.Serve(l) }
func (s *Server) Stop()                      { s.grpcServer.GracefulStop() }
