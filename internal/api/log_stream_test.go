package api

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	kubetaskv1 "kubetask.io/kubetask/api/v1"
	"kubetask.io/kubetask/internal/api/middleware"
)

const testLogNamespace = "default"

func TestAuthenticatedLogStreamContinuesAfterAuthenticationTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstream, second, upstreamDone := newLogStreamUpstream(t)
	defer upstream.Close()
	router, calls, accessCalls := newAuthenticatedLogStreamRouter(t, upstream.URL)
	server := httptest.NewServer(router.engine)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/tasks/stream-task/logs?follow=true", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer opaque-token")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("open live SSE stream: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatal("expected an authenticated SSE response")
	}
	reader := bufio.NewReader(resp.Body)
	assertLogStreamEvent(t, reader, "first")
	timer := time.NewTimer(3200 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		t.Fatal("request ended before the authentication timeout boundary")
	}
	close(second)
	assertLogStreamEvent(t, reader, "second")
	if calls.Load() != 1 {
		t.Errorf("authentication calls = %d, want one per SSE request", calls.Load())
	}
	if accessCalls.Load() != 2 {
		t.Errorf("log authorization calls = %d, want Task and Pod log checks", accessCalls.Load())
	}
	cancel()
	select {
	case <-upstreamDone:
	case <-time.After(2 * time.Second):
		t.Error("client cancellation did not close the upstream log request")
	}
	t.Run("follow ends at upstream EOF", func(t *testing.T) {
		assertLogStreamEOF(t, server)
	})
}

func newLogStreamUpstream(t *testing.T) (*httptest.Server, chan struct{}, <-chan struct{}) {
	t.Helper()
	second := make(chan struct{})
	upstreamDone := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/namespaces/default/pods/stream-pod/log" || r.URL.Query().Get("follow") != "true" {
			t.Error("unexpected upstream log request")
		}
		w.Header().Set("Content-Type", "text/plain")
		if r.URL.Query().Get("tailLines") == "1" {
			_, _ = fmt.Fprintln(w, "final")
			return
		}
		defer close(upstreamDone)
		_, _ = fmt.Fprintln(w, "first")
		w.(http.Flusher).Flush()
		select {
		case <-second:
			_, _ = fmt.Fprintln(w, "second")
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			return
		}
		<-r.Context().Done()
	}))
	return upstream, second, upstreamDone
}

func newAuthenticatedLogStreamRouter(t *testing.T, upstreamURL string) (*Router, *atomic.Int32, *atomic.Int32) {
	t.Helper()
	clientset, err := kubernetes.NewForConfig(&rest.Config{Host: upstreamURL})
	if err != nil {
		t.Fatal(err)
	}
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{kubetaskv1.AddToScheme, batchv1.AddToScheme, corev1.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatal(err)
		}
	}
	k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		&kubetaskv1.Task{Name: "stream-task"},
		&batchv1.Job{Name: "stream-job", Namespace: testLogNamespace, Labels: map[string]string{"kubetask.io/task": "stream-task"}},
		&corev1.Pod{Name: "stream-pod", Namespace: testLogNamespace, Labels: map[string]string{"job-name": "stream-job"}},
	).Build()
	calls := new(atomic.Int32)
	a := routerAuthenticatorFunc(func(context.Context, string) (*authenticationv1.UserInfo, error) {
		calls.Add(1)
		return &authenticationv1.UserInfo{Username: "system:serviceaccount:team-a:ci"}, nil
	})
	accessCalls := new(atomic.Int32)
	z := routerAuthorizerFunc(func(_ context.Context, _ *authenticationv1.UserInfo, attributes authorizationv1.ResourceAttributes) error {
		accessCalls.Add(1)
		if attributes.Resource == "pods" && (attributes.Namespace != testLogNamespace || attributes.Name != "stream-pod" || attributes.Subresource != "log" || attributes.Verb != testGetVerb) {
			t.Error("log authorization must check the actual Pod and namespace")
		}
		return nil
	})
	return NewRouter(k8sClient, clientset, "", middleware.Authentication(a), middleware.Authorization(z)), calls, accessCalls
}

func assertLogStreamEOF(t *testing.T, server *httptest.Server) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/tasks/stream-task/logs?follow=true&tail=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer opaque-token")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK || string(body) != "data: final\n\n" {
		t.Fatalf("expected final event and natural EOF; status %d, body %q, error %v", resp.StatusCode, body, err)
	}
}

func assertLogStreamEvent(t *testing.T, reader *bufio.Reader, want string) {
	t.Helper()
	line, err := reader.ReadString('\n')
	if err != nil || line != "data: "+want+"\n" {
		t.Fatalf("live SSE event was not delivered: %v", err)
	}
	if separator, err := reader.ReadString('\n'); err != nil || separator != "\n" {
		t.Fatal("invalid SSE event separator")
	}
}
