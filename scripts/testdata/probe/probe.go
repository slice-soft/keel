// Package probe is copied into the dr-services smoke project. The scaffold
// wires redis and jwt but no route uses them, so this module gives the smoke
// test something to call: the cache through contracts.Cache, and a route
// behind the JWT guard that echoes the claims of an OAuth-issued token.
package probe

import (
	"time"

	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core"
	"github.com/slice-soft/ss-keel-core/core/httpx"
	"github.com/slice-soft/ss-keel-jwt/jwt"
)

type Module struct {
	cache contracts.Cache
	auth  *jwt.JWT
}

func NewModule(cache contracts.Cache, auth *jwt.JWT) *Module {
	return &Module{cache: cache, auth: auth}
}

func (m *Module) Register(app *core.App) { app.RegisterController(m) }

func (m *Module) Routes() []httpx.Route {
	return []httpx.Route{
		httpx.PUT("/probe/cache/:key", m.put),
		httpx.GET("/probe/cache/:key", m.get),
		httpx.DELETE("/probe/cache/:key", m.del),
		httpx.GET("/probe/me", m.me).Use(m.auth.Middleware()),
	}
}

func (m *Module) put(c *httpx.Ctx) error {
	if err := m.cache.Set(c.UserContext(), c.Params("key"), c.Body(), time.Minute); err != nil {
		return err
	}
	return c.NoContent()
}

func (m *Module) get(c *httpx.Ctx) error {
	v, err := m.cache.Get(c.UserContext(), c.Params("key"))
	if err != nil {
		return err
	}
	if v == nil {
		return c.NotFound()
	}
	return c.OK(map[string]string{"value": string(v)})
}

func (m *Module) del(c *httpx.Ctx) error {
	if err := m.cache.Delete(c.UserContext(), c.Params("key")); err != nil {
		return err
	}
	return c.NoContent()
}

func (m *Module) me(c *httpx.Ctx) error {
	claims, _ := jwt.ClaimsFromCtx(c.Ctx)
	return c.OK(claims)
}
