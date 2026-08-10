package server

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"

	"backend/internal/config"
	"backend/internal/middleware"
	"backend/pkg/cache"
)

type Server struct {
	cfg       *config.Config
	db        *firestore.Client
	engine    *gin.Engine
	roleCache cache.RoleCache
}

func New(cfg *config.Config, db *firestore.Client) *Server {
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())

	roleCache := cache.NewRoleCache(0)

	return &Server{
		cfg:       cfg,
		db:        db,
		engine:    engine,
		roleCache: roleCache,
	}
}

func (s *Server) Run() error {
	addr := fmt.Sprintf(":%s", s.cfg.Port)
	return s.engine.Run(addr)
}
