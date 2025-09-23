package grpcserver

import (
    "context"
    "net"
    "testing"

    authv3 "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
    "google.golang.org/grpc"
)

func TestCheck_AllowAndDeny(t *testing.T) {
    s := New("good")
    ln, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatal(err) }
    defer s.Stop()
    go s.Serve(ln)

    conn, err := grpc.Dial(ln.Addr().String(), grpc.WithInsecure())
    if err != nil { t.Fatal(err) }
    defer conn.Close()
    cli := authv3.NewAuthorizationClient(conn)

    // Allow by bearer
    req := &authv3.CheckRequest{Attributes: &authv3.AttributeContext{Request: &authv3.AttributeContext_Request{Http: &authv3.AttributeContext_HttpRequest{
        Path: "/", Headers: map[string]string{"authorization": "Bearer good"},
    }}}}
    resp, err := cli.Check(context.Background(), req)
    if err != nil { t.Fatalf("check error: %v", err) }
    if _, ok := resp.GetHttpResponse().(*authv3.CheckResponse_OkResponse); !ok {
        t.Fatalf("expected ok response")
    }

    // Deny by path
    req2 := &authv3.CheckRequest{Attributes: &authv3.AttributeContext{Request: &authv3.AttributeContext_Request{Http: &authv3.AttributeContext_HttpRequest{
        Path: "/deny",
    }}}}
    resp2, err := cli.Check(context.Background(), req2)
    if err != nil { t.Fatalf("check error: %v", err) }
    if _, ok := resp2.GetHttpResponse().(*authv3.CheckResponse_DeniedResponse); !ok {
        t.Fatalf("expected denied response")
    }
}

func TestCheck_QueryDecision(t *testing.T) {
    s := New("good")
    ln, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatal(err) }
    defer s.Stop()
    go s.Serve(ln)

    conn, err := grpc.Dial(ln.Addr().String(), grpc.WithInsecure())
    if err != nil { t.Fatal(err) }
    defer conn.Close()
    cli := authv3.NewAuthorizationClient(conn)

    req := &authv3.CheckRequest{Attributes: &authv3.AttributeContext{Request: &authv3.AttributeContext_Request{Http: &authv3.AttributeContext_HttpRequest{
        Path: "/foo?decision=allow",
    }}}}
    resp, err := cli.Check(context.Background(), req)
    if err != nil { t.Fatalf("check error: %v", err) }
    if _, ok := resp.GetHttpResponse().(*authv3.CheckResponse_OkResponse); !ok {
        t.Fatalf("expected ok response for query allow")
    }
}
