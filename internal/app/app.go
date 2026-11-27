package app

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/julienschmidt/httprouter"
	"github.com/pressly/goose/v3"
	"github.com/rs/cors"
	pb_prod_products "github.com/stfprod17/production-service-contracts/gen/go/prod/products/v1"
	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"net"
	"net/http"
	_ "production_service/docs"
	"production_service/internal/config"
	grpc_v1_product "production_service/internal/controller/grpc/v1/product"
	http_product "production_service/internal/controller/http/product"
	"production_service/internal/dal/postgres/migrations"
	policy_product "production_service/internal/domain/policy/product"
	"production_service/internal/domain/product/dao"
	"production_service/internal/domain/product/service"
	"production_service/pkg/common/core/clock"
	"production_service/pkg/common/core/closer"
	"production_service/pkg/common/core/identity"
	"production_service/pkg/common/errors"
	"production_service/pkg/common/logging"
	psql "production_service/pkg/postgresql"
	"time"
)

type App struct {
	cfg                  *config.Config
	router               *httprouter.Router
	httpServer           *http.Server
	grpcServer           *grpc.Server
	productServiceServer pb_prod_products.ProductServiceServer
}

func NewApp(ctx context.Context, cfg *config.Config) (App, error) {
	router := httprouter.New()
	router.Handler(http.MethodGet, "/swagger", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently))
	router.Handler(http.MethodGet, "/swagger/*any", httpSwagger.WrapHandler)
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.PostgreSQL.Username, cfg.PostgreSQL.Password, cfg.PostgreSQL.Host, cfg.PostgreSQL.Port, cfg.PostgreSQL.Database)
	pgClient, err := psql.NewClient(ctx, 5, 3*time.Second, dsn, false)
	if err != nil {
		return App{}, errors.Wrap(err, "psql.NewClient")
	}
	closer.AddN(pgClient)
	storage := dao.NewProductStorage(pgClient)
	svc := service.NewProductService(storage)
	policy := policy_product.NewProductPolicy(svc, identity.NewGenerator(), clock.New())
	grpcServer := grpc_v1_product.NewServer(policy, pb_prod_products.UnimplementedProductServiceServer{})
	handler := http_product.NewHandler(policy, cfg.AppConfig.AdminUser.Email, cfg.AppConfig.AdminUser.Password)
	router.Handler(http.MethodGet, "/api/products", http.HandlerFunc(handler.All))
	router.Handler(http.MethodPost, "/api/products", http.HandlerFunc(handler.Create))
	router.Handler(http.MethodGet, "/api/products/:id", http.HandlerFunc(handler.Get))
	router.Handler(http.MethodPut, "/api/products/:id", http.HandlerFunc(handler.Update))
	router.Handler(http.MethodDelete, "/api/products/:id", http.HandlerFunc(handler.Delete))
	router.Handler(http.MethodPost, "/api/auth/login", http.HandlerFunc(handler.Login))
	router.Handler(http.MethodGet, "/api/health", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	router.Handler(http.MethodGet, "/", http.FileServer(http.Dir("web")))
	router.Handler(http.MethodGet, "/product.html", http.FileServer(http.Dir("web")))
	router.Handler(http.MethodGet, "/cart.html", http.FileServer(http.Dir("web")))
	router.Handler(http.MethodGet, "/assets/*filepath", http.StripPrefix("/assets/", http.FileServer(http.Dir("web"))))
	return App{cfg: cfg, router: router, productServiceServer: grpcServer}, nil
}
func (a *App) Run(ctx context.Context) error {
	if err := a.migrate(ctx); err != nil {
		return err
	}
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return a.startHTTP(ctx) })
	g.Go(func() error { return a.startGRPC(ctx, a.productServiceServer) })
	return g.Wait()
}
func (a *App) startGRPC(ctx context.Context, s pb_prod_products.ProductServiceServer) error {
	l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", a.cfg.GRPC.IP, a.cfg.GRPC.Port))
	if err != nil {
		return err
	}
	a.grpcServer = grpc.NewServer()
	pb_prod_products.RegisterProductServiceServer(a.grpcServer, s)
	reflection.Register(a.grpcServer)
	logging.L(ctx).Info("gRPC server started")
	return a.grpcServer.Serve(l)
}
func (a *App) startHTTP(ctx context.Context) error {
	l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", a.cfg.HTTP.IP, a.cfg.HTTP.Port))
	if err != nil {
		return err
	}
	c := cors.New(cors.Options{AllowedMethods: a.cfg.HTTP.CORS.AllowedMethods, AllowedOrigins: a.cfg.HTTP.CORS.AllowedOrigins, AllowCredentials: a.cfg.HTTP.CORS.AllowCredentials, AllowedHeaders: a.cfg.HTTP.CORS.AllowedHeaders, OptionsPassthrough: a.cfg.HTTP.CORS.OptionsPassthrough, ExposedHeaders: a.cfg.HTTP.CORS.ExposedHeaders, Debug: a.cfg.HTTP.CORS.Debug})
	a.httpServer = &http.Server{Handler: c.Handler(a.router), WriteTimeout: a.cfg.HTTP.WriteTimeout, ReadTimeout: a.cfg.HTTP.ReadTimeout}
	logging.L(ctx).Info("HTTP server started")
	if err := a.httpServer.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return a.httpServer.Shutdown(context.Background())
}
func (a *App) migrate(ctx context.Context) error {
	stdlib.GetDefaultDriver()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", a.cfg.PostgreSQL.Username, a.cfg.PostgreSQL.Password, a.cfg.PostgreSQL.Host, a.cfg.PostgreSQL.Port, a.cfg.PostgreSQL.Database)
	db, err := goose.OpenDBWithDriver("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	goose.SetBaseFS(migrations.Content)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db, ".")
}
