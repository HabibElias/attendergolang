package router

import "github.com/gofiber/fiber/v2"

// chain attaches middleware per route. Fiber's Group("", mw...) registers mw
// for the whole prefix, which ran auth/audit twice on overlapping groups.
type chain struct {
	r  fiber.Router
	mw []fiber.Handler
}

func newChain(r fiber.Router, mw ...fiber.Handler) chain { return chain{r: r, mw: mw} }

func (c chain) with(extra ...fiber.Handler) chain {
	return chain{r: c.r, mw: append(append([]fiber.Handler{}, c.mw...), extra...)}
}

func (c chain) handlers(h fiber.Handler) []fiber.Handler {
	return append(append([]fiber.Handler{}, c.mw...), h)
}

func (c chain) Get(p string, h fiber.Handler)    { c.r.Get(p, c.handlers(h)...) }
func (c chain) Post(p string, h fiber.Handler)   { c.r.Post(p, c.handlers(h)...) }
func (c chain) Put(p string, h fiber.Handler)    { c.r.Put(p, c.handlers(h)...) }
func (c chain) Patch(p string, h fiber.Handler)  { c.r.Patch(p, c.handlers(h)...) }
func (c chain) Delete(p string, h fiber.Handler) { c.r.Delete(p, c.handlers(h)...) }
