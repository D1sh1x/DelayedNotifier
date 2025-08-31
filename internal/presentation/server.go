package presentation

import (
	"context"
	"net/http"
	"notification/internal/config"
	"notification/internal/infrastructure/factory"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/ginext"
)

type Server struct {
	cfg     *config.Config
	router  *ginext.Engine
	log     *zerolog.Logger
	server  *http.Server
	factory *factory.DependencyFactory
}

func NewServer(cfg *config.Config, log *zerolog.Logger) *Server {
	return &Server{
		cfg:     cfg,
		log:     log,
		router:  ginext.New(),
		server:  &http.Server{},
		factory: factory.NewDependencyFactory(cfg, log),
	}
}

func (s *Server) Start() error {

	InitRoutes(s.router, s.log, s.factory)

	s.server = &http.Server{
		Addr:         s.cfg.HTTPServer.Port,
		Handler:      s.router,
		ReadTimeout:  s.cfg.HTTPServer.Timeout,
		WriteTimeout: s.cfg.HTTPServer.Timeout,
		IdleTimeout:  s.cfg.HTTPServer.IdleTimeout,
	}
	return s.server.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
