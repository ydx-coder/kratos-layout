package data

import (
	"context"
	"fmt"
	"time"

	"ariga.io/sqlcomment"
	"github.com/julibits/kratos-layout/internal/conf"
	"github.com/julibits/kratos-layout/internal/utils"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/julibits/kratos-layout/internal/gen/database/ent"

	_ "github.com/lib/pq"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewEntClient, NewDriver)

// Data .
type Data struct {
	db  *ent.Client
	log *log.Helper
}

// NewData .
func NewData(entClient *ent.Client, logger log.Logger) (*Data, func(), error) {
	log := log.NewHelper(logger)
	d := &Data{
		db:  entClient,
		log: log,
	}
	return d, func() {
		if err := d.db.Close(); err != nil {
			log.Error(err)
		}
	}, nil
}

func NewEntClient(drv dialect.Driver, config *conf.Data) *ent.Client {
	client := ent.NewClient(ent.Driver(drv))
	if config.TenantMode == utils.TenantModeLogical.String() {
		client.Intercept(utils.TenantInterceptor())
		client.Use(utils.TenantHook())
	}
	return client
}

func NewDriver(config *conf.Data, logger log.Logger) dialect.Driver {
	db, err := sql.Open(
		config.Database.Driver,
		config.Database.Source,
	)

	if err != nil {
		panic(err)
	}

	l := log.NewHelper(log.With(logger, "module", "sql"))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	if err := db.DB().PingContext(ctx); err != nil {
		l.Fatalf("failed opening connection to db: %v", err)
	}

	var drv dialect.Driver = db
	if config.TenantMode == utils.TenantModeRLS.String() {
		drv = utils.NewTenantDriver(drv)
	}
	if config.RunMode != conf.RunMode_PROD {
		drv = dialect.DebugWithContext(
			drv,
			func(ctx context.Context, v ...any) {
				l.WithContext(ctx).Info(v)
			})
	}

	drv = sqlcomment.NewDriver(drv,
		sqlcomment.WithTagger(
			// set trace_id in comment
			utils.TraceIDCommenter{},
		),
		sqlcomment.WithTags(sqlcomment.Tags{
			sqlcomment.KeyApplication: "your-service-name",
		}),
	)

	return drv
}

func WithTx(ctx context.Context, client *ent.Client, fn func(ctx context.Context, tx *ent.Tx) error) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	txctx := ent.NewTxContext(ctx, tx)
	if err := fn(txctx, tx); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			err = fmt.Errorf("rolling back transaction: %w", rerr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}
	return nil
}
