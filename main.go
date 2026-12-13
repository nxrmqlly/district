package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/nxrmqlly/district/app"
	"github.com/nxrmqlly/district/config"
	"github.com/nxrmqlly/district/store"
)

func main() {
	godotenv.Load()
	ctx := context.Background()

	if handled, err := cli(ctx); handled {
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	config.MustEnv("POSTGRES_CONNSTR", "BIND_ADDR")
	config.MustLoad()

	if err := store.Migrate(ctx, os.Getenv("POSTGRES_CONNSTR")); err != nil {
		log.Fatal(err)
	}
	log.Println("migrations: ok")

	poolCfg, err := pgxpool.ParseConfig(os.Getenv("POSTGRES_CONNSTR"))
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	router, err := app.NewRouter(pool)
	if err != nil {
		log.Fatal(err)
	}

	kw := app.NewKarmaWorker(pool)
	kw.SpawnAll(ctx)

	cw := app.NewCleanupWorker(pool)
	cw.Start(ctx)

	log.Printf("BIND_ADDR ==== %s", os.Getenv("BIND_ADDR"))

	srv := http.Server{
		Addr:    os.Getenv("BIND_ADDR"),
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func cli(ctx context.Context) (bool, error) {
	addAdmin := flag.String("add-admin", "", "promote user to admin")
	removeAdmin := flag.String("remove-admin", "", "demote admin to user")
	flag.Parse()

	if (*addAdmin != "" && *removeAdmin != "") || flag.NArg() > 0 {
		flag.Usage()
		return true, fmt.Errorf("invalid arguments")
	}

	if *addAdmin == "" && *removeAdmin == "" {
		return false, nil
	}

	config.MustEnv("POSTGRES_CONNSTR")
	poolCfg, err := pgxpool.ParseConfig(os.Getenv("POSTGRES_CONNSTR"))
	if err != nil {
		return true, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return true, err
	}
	defer pool.Close()

	if *addAdmin != "" {
		return true, runAdminCommand(ctx, pool, *addAdmin, true)
	}

	return true, runAdminCommand(ctx, pool, *removeAdmin, false)

}

func runAdminCommand(ctx context.Context, pool *pgxpool.Pool, username string, add bool) error {
	q := store.New(pool)

	var rows int64
	var err error

	if add {
		rows, err = q.AddAdmin(ctx, username)
	} else {
		rows, err = q.RemoveAdmin(ctx, username)
	}

	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("user not found or already in requested state")
	}

	if add {
		log.Printf("promoted %q to admin", username)
	} else {
		log.Printf("demoted %q to user", username)
	}

	return nil
}
