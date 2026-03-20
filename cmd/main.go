package main

import (
	"Bozon/go-graphql/graph"
	usersDal "Bozon/internal/account/dal"
	"Bozon/internal/account/dal/memory"
	"Bozon/internal/account/dal/postgres"
	commentsDal "Bozon/internal/comments/dal"
	commentMemoryDal "Bozon/internal/comments/dal/memory"
	commentDal "Bozon/internal/comments/dal/postgres"
	"Bozon/internal/comments/services"
	"Bozon/internal/infrastructure/cfg"
	"Bozon/internal/infrastructure/db"
	httpAuth "Bozon/internal/infrastructure/http"
	postsDal "Bozon/internal/posts/dal"
	postMemoryDal "Bozon/internal/posts/dal/memory"
	dal "Bozon/internal/posts/dal/postgres"
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gorilla/websocket"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/vektah/gqlparser/v2/ast"
	"go.uber.org/zap"
)

func main() {
	config := cfg.Load()
	storeType := flag.String("store", config.StoreType, "Выбор хранилища из .env при старте postgres или in-memory")
	flag.Parse()
	config.StoreType = *storeType

	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	defer func(logger *zap.Logger) {
		err = logger.Sync()
		if err != nil {
			logger.Fatal("Failed to sync logger", zap.Error(err))
		}
	}(logger)

	var dbConn *sqlx.DB
	var userRepo usersDal.UserRepository
	var postRepo postsDal.PostRepository
	var commentRepo commentsDal.CommentRepository

	if config.StoreType == "memory" {
		logger.Info("starting on memory storage")
		userRepo = memory.NewUserRepository()
		postRepo = postMemoryDal.NewPostRepository()
		commentRepo = commentMemoryDal.NewCommentRepository()
	} else {
		logger.Info("starting on postgreSQL storage")
		dbCtx, cancelDb := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelDb()

		dbConn, err = sqlx.ConnectContext(dbCtx, "postgres", config.DatabaseURL)
		if err != nil {
			logger.Fatal("failed to connect to database", zap.Error(err))
		}

		defer func(db *sqlx.DB) {
			err = db.Close()
			if err != nil {
				logger.Fatal("failed to close database connection", zap.Error(err))
			}
		}(dbConn)

		userRepo = postgres.NewUserRepository(logger)
		postRepo = dal.NewPostRepository(logger)
		commentRepo = commentDal.NewCommentRepository(logger)
	}

	dbContext := db.NewContext(dbConn, userRepo, postRepo, commentRepo)
	commentSubscribe := services.NewCommentSubscribe()

	resolver := &graph.Resolver{
		DBContext:  dbContext,
		Logger:     logger,
		CommentHub: commentSubscribe,
	}

	server := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	server.AddTransport(&transport.Websocket{
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		KeepAlivePingInterval: 10 * time.Second,
	})

	srv := &http.Server{
		Addr:           ":8080",
		Handler:        nil,
		ReadTimeout:    3 * time.Second,
		WriteTimeout:   3 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	server.AddTransport(transport.POST{})
	server.AddTransport(transport.GET{})
	server.AddTransport(transport.Options{})

	server.Use(extension.Introspection{})
	server.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	http.Handle("/", playground.Handler("GraphQL", "/query"))
	http.Handle("/query", httpAuth.AuthMiddleware(server))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("connect to http://localhost:8080/ for GraphQL playground")
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("failed to start server", zap.Error(err))
		}
	}()

	<-quit
	logger.Info("shutting down server...")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelShutdown()

	if err = srv.Shutdown(shutdownCtx); err != nil {
		logger.Fatal("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server exited gracefully")
}
