package main

import (
	"context"
	"database/sql"
	"log"
	"log/slog"
	"net"
	"os"
	"testnotes/cmd/back/internal/api"
	"testnotes/cmd/back/internal/repo"

	pb "testnotes/pkg/api/proto/v1"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gopkg.in/yaml.v3"
)

type Config struct {
	DSN        string `yaml:"dsn"`
	Host       string `yaml:"host"`
	HostGRPC   string `yaml:"host_grpc"`
	MigrateDir string `yaml:"migrate_dir"`
	Driver     string `yaml:"driver"`
	LogLevel   int    `yaml:"loglevel"`
}

func main() {

	yamlConfig, err := os.ReadFile("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config
	err = yaml.Unmarshal(yamlConfig, &cfg)
	if err != nil {
		log.Fatal(err)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.Level(cfg.LogLevel),
	}))

	migrator, err := migrate.New(cfg.MigrateDir, cfg.DSN)
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		log.Error(err.Error())
		os.Exit(1)
	}

	rowSQLConn, err := sql.Open(cfg.Driver, cfg.DSN)
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

	repo := repo.NewRepository(rowSQLConn)

	notesGrpcServer := api.GrpcServer{
		Database: repo,
	}
	ln, err := net.Listen("tcp", cfg.HostGRPC)
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

	loggingOpts := []logging.Option{
		logging.WithLogOnEvents(
			logging.StartCall,       // --
			logging.FinishCall,      // --
			logging.PayloadReceived, // --
			logging.PayloadSent,     // --
		),
	}
	server := grpc.NewServer(
		grpc.Creds(insecure.NewCredentials()),
		grpc.ChainUnaryInterceptor(
			logging.UnaryServerInterceptor(interceptorLogger(log), loggingOpts...),
		),
	)
	pb.RegisterNotesApiServer(server, &notesGrpcServer)

	log.Warn("GRPC server - started")
	if err = server.Serve(ln); err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

}

func interceptorLogger(l *slog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		l.Log(ctx, slog.Level(lvl), msg, fields...)
	})
}
