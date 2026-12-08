package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rojakkurniawan/concertic-event-service/config"
	amqpctrl "github.com/rojakkurniawan/concertic-event-service/internal/controller/amqp"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	cacheSessionRepo "github.com/rojakkurniawan/concertic-event-service/internal/repo/cache/session"
	persistEventRepo "github.com/rojakkurniawan/concertic-event-service/internal/repo/persistent/event"
	persistReservationRepo "github.com/rojakkurniawan/concertic-event-service/internal/repo/persistent/reservation"
	persistTicketRepo "github.com/rojakkurniawan/concertic-event-service/internal/repo/persistent/ticket"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase/event"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase/reservation"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase/ticket"
	"github.com/rojakkurniawan/concertic-event-service/pkg/httpserver"
	"github.com/rojakkurniawan/concertic-event-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-event-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-event-service/pkg/metrics"
	"github.com/rojakkurniawan/concertic-event-service/pkg/postgres"
	"github.com/rojakkurniawan/concertic-event-service/pkg/rabbitmq/direct"
	rmqserver "github.com/rojakkurniawan/concertic-event-service/pkg/rabbitmq/direct/server"
	"github.com/rojakkurniawan/concertic-event-service/pkg/redis"
)

type useCases struct {
	event  usecase.Event
	ticket usecase.Ticket
}

type servers struct {
	http *httpserver.Server
	amqp *rmqserver.Server
}

func initMetrics(cfg *config.Config) *metrics.Metrics {
	if !cfg.Metrics.Enabled {
		return nil
	}

	return metrics.New()
}

func initUseCases(pg *postgres.Postgres) useCases {
	eventRepo := persistEventRepo.New(pg)
	ticketRepo := persistTicketRepo.New(pg)

	return useCases{
		event:  event.New(eventRepo, ticketRepo),
		ticket: ticket.New(ticketRepo, eventRepo),
	}
}

func initServers(cfg *config.Config, pg *postgres.Postgres, redisClient *redis.Redis, rabbitClient *direct.Connection, uc useCases, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, m *metrics.Metrics, l logger.Interface) servers {
	httpServer := httpserver.New(l, httpserver.Port(cfg.HTTP.Port))
	healthCheckers := []restapi.HealthChecker{pg, redisClient, rabbitClient}

	restapi.NewRouter(httpServer.App, uc.event, uc.ticket, healthCheckers, jwtManager, sessionRepo, m, cfg.Swagger.Enabled, l)

	stockServer, err := rmqserver.New(
		cfg.RabbitMQ.URL,
		amqpctrl.Exchange,
		amqpctrl.Queues(),
		amqpctrl.NewRouter(reservation.New(persistReservationRepo.New(pg))),
		l,
		rmqserver.Prefetch(10),
	)
	if err != nil {
		l.Fatal(fmt.Errorf("app.initServers: rmqserver.New: %w", err))
	}

	return servers{http: httpServer, amqp: stockServer}
}

func (s *servers) startServers() {
	s.amqp.Start()
	s.http.Start()
}

func (s *servers) waitForShutdown(l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupt)

	select {
	case sig := <-interrupt:
		l.Info("app.servers.waitForShutdown: received signal: %s", sig.String())

	case err := <-s.http.Notify():
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.http.Notify: %w", err))

	case err := <-s.amqp.Notify():
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.amqp.Notify: %w", err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.Interface) {
	if err := s.amqp.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app.servers.shutdownServers: s.amqp.Shutdown: %w", err))
	}

	if err := s.http.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app.servers.shutdownServers: s.http.Shutdown: %w", err))
	}
}

// Run initializes application dependencies and manages the server lifecycle.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	jwtManager, err := jwt.New(cfg.JWT.Secret)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: jwt.New: %w", err))
	}

	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax), postgres.Timezone(cfg.PG.Timezone))
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: postgres.New: %w", err))
	}
	defer pg.Close()

	redisClient, err := redis.New(cfg.Redis.URL, redis.PoolSize(cfg.Redis.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: redis.New: %w", err))
	}
	defer redisClient.Close()

	sessionRepo := cacheSessionRepo.New(redisClient)

	rabbitClient, err := direct.New(cfg.RabbitMQ.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: direct.New: %w", err))
	}
	defer rabbitClient.Close()

	m := initMetrics(cfg)
	uc := initUseCases(pg)
	s := initServers(cfg, pg, redisClient, rabbitClient, uc, jwtManager, sessionRepo, m, l)

	s.startServers()

	l.Info("app.Run: %s version %s started", cfg.App.Name, cfg.App.Version)

	s.waitForShutdown(l)
}
