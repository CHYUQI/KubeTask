package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-logr/zapr"
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	authenticationclient "k8s.io/client-go/kubernetes/typed/authentication/v1"
	authorizationclient "k8s.io/client-go/kubernetes/typed/authorization/v1"
	corev1client "k8s.io/client-go/kubernetes/typed/core/v1"
	eventsclient "k8s.io/client-go/kubernetes/typed/events/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	kubetaskv1 "kubetask.io/kubetask/api/v1"
	"kubetask.io/kubetask/internal/api"
	"kubetask.io/kubetask/internal/api/middleware"
	"kubetask.io/kubetask/internal/auth"
	"kubetask.io/kubetask/internal/config"
	"kubetask.io/kubetask/internal/controller"
	"kubetask.io/kubetask/internal/logger"
	"kubetask.io/kubetask/internal/notification"
	// +kubebuilder:scaffold:imports
)

var (
	scheme = runtime.NewScheme()
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(kubetaskv1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

func main() {
	var configFile string
	flag.StringVar(&configFile, "config", "", "Path to config file (YAML).")
	flag.Bool("auth-enabled", false, "Require ServiceAccount authentication and RBAC authorization for the HTTP API.")
	flag.String("auth-audience", "", "Expected ServiceAccount token audience (required when auth-enabled is true).")
	// 以下 flag 仅用于注册（避免 flag.Parse 报错），实际值由 Viper 配置接管
	flag.String("metrics-bind-address", "0", "The address the metrics endpoint binds to.")
	flag.Bool("leader-elect", false, "Enable leader election for controller manager.")
	flag.String("health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.Parse()

	cfg, err := config.LoadConfig(configFile, flag.CommandLine)
	if err != nil {
		panic("failed to load configuration: " + err.Error())
	}

	log := logger.New(cfg)
	defer log.Sync()

	ctrl.SetLogger(zapr.NewLogger(log.Zap))

	setupLog := ctrl.Log.WithName("setup")

	if cfg.ConfigFile != "" {
		setupLog.Info("Loaded configuration file", "path", cfg.ConfigFile)
	}
	setupLog.Info("Logger initialized", "level", cfg.LogLevel, "format", cfg.LogFormat)

	apiAddr := fmt.Sprintf("%s:%d", cfg.APIHost, cfg.APIPort)

	restCfg, err := ctrl.GetConfig()
	if err != nil {
		if cfg.AuthEnabled {
			setupLog.Error(err, "HTTP authentication requires a Kubernetes configuration")
			os.Exit(1)
		}
		setupLog.Info("No Kubernetes cluster available, starting in standalone mode")
		runStandalone(apiAddr)
		return
	}

	disableHTTP2 := func(c *tls.Config) {
		setupLog.Info("Disabling HTTP/2")
		c.NextProtos = []string{"http/1.1"}
	}

	var tlsOpts []func(*tls.Config)
	if !cfg.EnableHTTP2 {
		tlsOpts = append(tlsOpts, disableHTTP2)
	}

	webhookServer := webhook.NewServer(webhook.Options{TLSOpts: tlsOpts})

	metricsServerOptions := metricsserver.Options{
		BindAddress:   cfg.MetricsAddr,
		SecureServing: cfg.SecureMetrics,
		TLSOpts:       tlsOpts,
	}

	if cfg.SecureMetrics {
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}

	mgr, err := ctrl.NewManager(restCfg, ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsServerOptions,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: cfg.HealthProbeAddr,
		LeaderElection:         cfg.EnableLeaderElection,
		LeaderElectionID:       "f652f07a.kubetask.io",
	})
	if err != nil {
		setupLog.Error(err, "Failed to create manager")
		os.Exit(1)
	}

	if err := setupManager(mgr, cfg); err != nil {
		setupLog.Error(err, "Failed to configure manager")
		os.Exit(1)
	}
	// +kubebuilder:scaffold:builder

	setupLog.Info("Starting manager")

	clientset, err := kubernetes.NewForConfig(mgr.GetConfig())
	if err != nil {
		setupLog.Error(err, "Failed to create Kubernetes clientset")
		os.Exit(1)
	}

	apiMiddleware, err := authenticationMiddleware(
		cfg, clientset.AuthenticationV1().TokenReviews(),
		clientset.AuthorizationV1().SubjectAccessReviews(), clientset.CoreV1(),
		clientset.EventsV1(),
	)
	if err != nil {
		setupLog.Error(err, "Failed to initialize HTTP API authentication")
		os.Exit(1)
	}
	setupLog.Info("HTTP API authentication and authorization configured", "enabled", cfg.AuthEnabled)
	router := api.NewRouter(mgr.GetClient(), clientset, apiAddr, apiMiddleware...)
	if err := router.ServeWeb(cfg.WebDir); err != nil {
		setupLog.Info("Web UI disabled", "error", err.Error())
	}
	go func() {
		setupLog.Info("Starting HTTP API server", "addr", apiAddr)
		if err := router.Run(); err != nil && err != http.ErrServerClosed {
			setupLog.Error(err, "HTTP API server stopped")
		}
	}()

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Failed to run manager")
		os.Exit(1)
	}

	setupLog.Info("Shutting down HTTP API server")
	_ = router.Shutdown(10 * time.Second)
}

// setupManager registers controllers, notification observers and health checks before startup.
func setupManager(mgr ctrl.Manager, cfg *config.Config) error {
	setupLog := ctrl.Log.WithName("setup")
	if err := (&controller.TaskReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		return fmt.Errorf("setup task controller: %w", err)
	}
	if err := (&controller.WorkflowReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		return fmt.Errorf("setup workflow controller: %w", err)
	}
	if cfg.WebhookEnabled {
		if err := notification.SetupWithManager(mgr, notification.Options{
			URL: cfg.WebhookURL, Timeout: cfg.WebhookTimeout, MaxRetries: cfg.WebhookMaxRetries,
		}); err != nil {
			return fmt.Errorf("setup outbound webhook notifications: %w", err)
		}
	}
	setupLog.Info("Outbound webhook notifications configured", "enabled", cfg.WebhookEnabled)
	if cfg.SMTPEnabled {
		if err := notification.SetupSMTPWithManager(mgr, notification.SMTPOptions{
			Address: cfg.SMTPAddress, TLSMode: cfg.SMTPTLS,
			Username: cfg.SMTPUsername, Password: cfg.SMTPPassword,
			From: cfg.SMTPFrom, To: cfg.SMTPTo,
			Timeout: cfg.SMTPTimeout, MaxRetries: cfg.SMTPMaxRetries,
			SubjectTemplate: cfg.SMTPSubjectTemplate, BodyTemplate: cfg.SMTPBodyTemplate,
		}); err != nil {
			return fmt.Errorf("setup email notifications: %w", err)
		}
	}
	setupLog.Info("Email notifications configured", "enabled", cfg.SMTPEnabled)
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return fmt.Errorf("add health check: %w", err)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return fmt.Errorf("add ready check: %w", err)
	}
	return nil
}

// authenticationMiddleware 构造认证及授权链；关闭时保留匿名模式。
// 构造过程不发送审查请求，权限或连接错误由请求阶段返回通用 503。
func authenticationMiddleware(
	cfg *config.Config, reviews authenticationclient.TokenReviewInterface,
	accessReviews authorizationclient.SubjectAccessReviewInterface,
	accounts corev1client.ServiceAccountsGetter,
	events eventsclient.EventsGetter,
) ([]gin.HandlerFunc, error) {
	if !cfg.AuthEnabled {
		return nil, nil
	}
	tokens, err := auth.NewServiceAccountAuthenticator(reviews, cfg.AuthAudience)
	if err != nil {
		return nil, fmt.Errorf("initialize API authentication: %w", err)
	}
	authorizer, err := auth.NewResourceAuthorizer(accessReviews)
	if err != nil {
		return nil, fmt.Errorf("initialize API authorization: %w", err)
	}
	var authenticator middleware.Authenticator = tokens
	if cfg.AuthAPIKeysFile != "" {
		authenticator = auth.NewAPIKeyAuthenticator(tokens, accounts, cfg.AuthAPIKeysFile)
	}
	handlers := []gin.HandlerFunc{middleware.Authentication(authenticator)}
	if cfg.TenantIsolationEnabled {
		handlers = append(handlers, middleware.TenantIsolation())
	}
	return append(handlers, middleware.Audit(events), middleware.Authorization(authorizer)), nil
}

func runStandalone(apiAddr string) {
	engine := gin.New()
	engine.Use(gin.Recovery())

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "no kubernetes cluster available",
			"message": "请先连接 Kubernetes 集群。确保 ~/.kube/config 存在且集群可达。",
		})
	})

	fmt.Printf("Standalone mode: listening on %s (no K8s cluster)\n", apiAddr)
	if err := engine.Run(apiAddr); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
