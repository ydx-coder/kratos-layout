package utils

import (
	"context"
	"fmt"
	"strings"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/julibits/kratos-layout/internal/gen/database/ent/intercept"
	ec "github.com/julibits/kratos-layout/internal/gen/errcodes"
	dj "github.com/julibits/lowcode/export"
)

type TenantMode string

const (
	TenantModeRLS      TenantMode = "rls"
	TenantModeLogical  TenantMode = "logical"
	TenantModeDisalbed TenantMode = "disabled"
)

func (t TenantMode) String() string {
	return string(t)
}

// 定义租户ID的context key
type tenantKey struct{}

// 设置租户ID到context
func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// 从context获取租户ID
func TenantFromContext(ctx context.Context) (string, error) {
	tid, ok := ctx.Value(tenantKey{}).(string)
	if !ok {
		tid = GetTenantIDFromMeta(ctx)
		if len(tid) == 0 {
			// 如果没有租户ID,返回错误
			return "", ec.ErrorBadRequestf("tenant_id not found")
		}
	}
	return tid, nil
}

// 多租户拦截器
func TenantInterceptor() ent.Interceptor {
	return intercept.TraverseFunc(func(ctx context.Context, q intercept.Query) error {
		// Apply a predicate/filter to all queries.
		tenantID, err := TenantFromContext(ctx)
		if err != nil {
			return err
		}
		q.WhereP(sql.FieldEQ("tenant_id", tenantID))
		return nil
	})
}

// 多租户Hook
func TenantHook() ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			tenantID, err := TenantFromContext(ctx)
			if err != nil {
				return nil, err
			}

			// 创建时设置租户ID
			if m.Op().Is(ent.OpCreate) {
				if setter, ok := m.(interface{ SetTenantID(string) }); ok {
					setter.SetTenantID(tenantID)
				}
			}

			// 更新和删除时添加租户过滤
			if m.Op().Is(ent.OpUpdateOne | ent.OpDeleteOne | ent.OpUpdate | ent.OpDelete) {
				if pred, ok := m.(interface{ WhereP(...func(*sql.Selector)) }); ok {
					pred.WhereP(sql.FieldEQ("tenant_id", tenantID))
				}
			}

			return next.Mutate(ctx, m)
		})
	}
}

// 使用postgre RLS 实现租户隔离
type TenantDriver struct {
	dialect.Driver
}

func NewTenantDriver(driver dialect.Driver) *TenantDriver {
	return &TenantDriver{Driver: driver}
}

// Exec adds tenant in ctx and calls the underlying driver Exec method.
func (t *TenantDriver) Exec(ctx context.Context, query string, args, v any) error {
	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return err
		}

		ctx = tenantCtx
	}

	return t.Driver.Exec(ctx, query, args, v)
}

// ExecContext adds tenant in ctx and calls the underlying driver ExecContext method if it is supported.
func (t *TenantDriver) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	drv, ok := t.Driver.(interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	})
	if !ok {
		return nil, fmt.Errorf("Driver.ExecContext is not supported")
	}

	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return nil, err
		}
		ctx = tenantCtx
	}

	return drv.ExecContext(ctx, query, args...)
}

// Query adds tenant in ctx and calls the underlying driver Query method.
func (t *TenantDriver) Query(ctx context.Context, query string, args, v any) error {
	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return err
		}
		ctx = tenantCtx
	}

	return t.Driver.Query(ctx, query, args, v)
}

// QueryContext adds tenant in ctx and calls the underlying driver QueryContext method if it is supported.
func (t *TenantDriver) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	drv, ok := t.Driver.(interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	})
	if !ok {
		return nil, fmt.Errorf("Driver.QueryContext is not supported")
	}

	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return nil, err
		}
		ctx = tenantCtx
	}

	return drv.QueryContext(ctx, query, args...)
}

// Tx adds tenant in ctx for the transaction and calls the underlying driver Tx command.
func (t *TenantDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := t.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &TenantTx{Tx: tx}, err
}

// Tx adds tenant for the transaction and calls the underlying driver Tx command.
type TenantTx struct {
	dialect.Tx
}

// Exec adds tenant and calls the underlying transaction Exec method.
func (t *TenantTx) Exec(ctx context.Context, query string, args, v any) error {
	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return err
		}
		ctx = tenantCtx
	}

	return t.Tx.Exec(ctx, query, args, v)
}

// ExecContext adds tenant and calls the underlying transaction ExecContext method if it is supported.
func (t *TenantTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	drv, ok := t.Tx.(interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	})
	if !ok {
		return nil, fmt.Errorf("Tx.ExecContext is not supported")
	}

	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return nil, err
		}
		ctx = tenantCtx
	}

	return drv.ExecContext(ctx, query, args...)
}

// Query adds tenant and calls the underlying transaction Query method.
func (t *TenantTx) Query(ctx context.Context, query string, args, v any) error {
	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return err
		}
		ctx = tenantCtx
	}

	return t.Tx.Query(ctx, query, args, v)
}

// QueryContext adds tenant and calls the underlying transaction QueryContext method if it is supported.
func (t *TenantTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	drv, ok := t.Tx.(interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	})
	if !ok {
		return nil, fmt.Errorf("Tx.QueryContext is not supported")
	}

	if !isDDL(query) {
		tenantCtx, err := tenantDrvCtx(ctx)
		if err != nil {
			return nil, err
		}
		ctx = tenantCtx
	}

	return drv.QueryContext(ctx, query, args...)
}

// set tenant in drv context
func tenantDrvCtx(ctx context.Context) (context.Context, error) {
	if dj.IsDDL(ctx) {
		return ctx, nil
	}

	tenantID, err := TenantFromContext(ctx)
	if err != nil {
		return nil, ec.ErrorBadRequestf("tenant_id not found")
	}
	if len(tenantID) == 0 {
		return ctx, nil
	}
	ctx = sql.WithVar(ctx, "app.current_tenant", tenantID)
	return ctx, nil
}

// atlas 引擎跳过检查
func isDDL(query string) bool {
	query = strings.ToLower(query)
	return strings.Contains(query, "current_setting(") ||
		strings.Contains(query, "current_timestamp")
}
