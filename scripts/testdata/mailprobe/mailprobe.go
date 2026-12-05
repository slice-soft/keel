// Package mailprobe is copied into the dr-mail smoke project. keel add mail
// wires a mailer but no route uses it, so this module sends one message
// through contracts.Mailer for the smoke test to find in Mailpit.
package mailprobe

import (
	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core"
	"github.com/slice-soft/ss-keel-core/core/httpx"
)

type Module struct {
	mailer contracts.Mailer
}

func NewModule(m contracts.Mailer) *Module { return &Module{mailer: m} }

func (m *Module) Register(app *core.App) { app.RegisterController(m) }

func (m *Module) Routes() []httpx.Route {
	return []httpx.Route{
		httpx.POST("/probe/mail", m.send),
	}
}

func (m *Module) send(c *httpx.Ctx) error {
	res, err := m.mailer.Send(c.UserContext(), contracts.Mail{
		To:       []string{"smoke@example.com"},
		Subject:  "keel smoke",
		TextBody: "hi from keel",
		Attachments: []contracts.MailAttachment{
			{Filename: "a.txt", ContentType: "text/plain", Data: []byte("x")},
		},
	})
	if err != nil {
		return err
	}
	return c.OK(map[string]string{"id": res.ID})
}
