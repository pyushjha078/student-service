package app

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Pyushj/student-service/internal/config"
	"github.com/Pyushj/student-service/internal/store/postgres"
	"github.com/Pyushj/student-service/internal/student"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type Application struct {
	cfg *config.Config
	db  *sql.DB
	web *fiber.App
}

func New(cfg *config.Config) (*Application, error) {
	db, err := postgres.Open(cfg.Database.DSN, cfg.Database.MaxOpenConns, cfg.Database.MaxIdleConns, cfg.Database.ConnMaxLifetime)
	if err != nil {
		return nil, err
	}

	if err := postgres.EnsureSchema(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, err
	}

	service := student.NewService(student.NewRepository(db))
	handler := student.NewHandler(service)

	web := fiber.New(fiber.Config{
		AppName:               "student-service",
		DisableStartupMessage: true,
		ReadTimeout:           cfg.HTTPServer.ReadTimeout,
		WriteTimeout:          cfg.HTTPServer.WriteTimeout,
		IdleTimeout:           cfg.HTTPServer.IdleTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			if fiberErr, ok := err.(*fiber.Error); ok {
				return c.Status(fiberErr.Code).JSON(fiber.Map{"error": fiberErr.Message})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
		},
	})

	web.Use(recover.New())
	web.Use(logger.New())
	handler.Register(web)

	return &Application{
		cfg: cfg,
		db:  db,
		web: web,
	}, nil
}

func (a *Application) Run() error {
	return a.web.Listen(a.cfg.HTTPServer.Address)
}

func (a *Application) Shutdown(ctx context.Context) error {
	if a.web != nil {
		_ = a.web.ShutdownWithContext(ctx)
	}

	if a.db != nil {
		return a.db.Close()
	}
	return nil
}

func (a *Application) String() string {
	return fmt.Sprintf("student-service(%s)", a.cfg.Env)
}
