<img src="https://cdn.slicesoft.dev/boat.svg" width="400" />

# Keel

**Real structure for Go APIs, no magic.**

Keel is a Go framework and CLI for building REST APIs. It gives you modules,
controllers, services, guards and OpenAPI docs, wired with plain constructors:
no decorators and no dependency injection container.

![Keel creates a project, adds GORM, generates a CRUD module and starts the server](.github/assets/demo.gif)

[![CI](https://github.com/slice-soft/ss-keel-core/actions/workflows/ci.yml/badge.svg)](https://github.com/slice-soft/ss-keel-core/actions)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
[![Go Report Card](https://goreportcard.com/badge/github.com/slice-soft/ss-keel-core)](https://goreportcard.com/report/github.com/slice-soft/ss-keel-core)
[![Go Reference](https://pkg.go.dev/badge/github.com/slice-soft/ss-keel-core.svg)](https://pkg.go.dev/github.com/slice-soft/ss-keel-core)
![License](https://img.shields.io/badge/License-MIT-green)
![Made in Colombia](https://img.shields.io/badge/Made%20in-Colombia-FCD116?labelColor=003893)


## Quick start

You need Go 1.26+ and Git.

```bash
# Homebrew
brew install slice-soft/tap/keel

# or Go
go install github.com/slice-soft/keel@latest
```

```bash
keel new my-app
cd my-app
keel generate module users
keel run dev
```

`keel run dev` uses [Air](https://github.com/air-verse/air) for live reload;
`keel new` offers to install it. With `keel new --no-air`, it runs the app with
`go run` instead.

`keel new` asks one question: where the code will live, for example
`github.com/acme`. It remembers your answer for the next project.

Open:

- http://localhost:7331/users, your new module
- http://localhost:7331/docs, Swagger UI generated from your routes
- http://localhost:7331/health, the health check

### Add a database

```bash
keel add gorm
keel generate module products --gorm
sqlite3 ./app.db < db/schema/products.sql
```

This generates a module with list, get, create, update, patch and delete routes,
backed by SQLite by default. Keel writes the SQL schema but does not run
migrations: until you apply it, `/products` answers with an error.

## What the code looks like

This is what `keel generate module users` writes. It is your code from then on:

```go
func (c *UsersController) Routes() []httpx.Route {
	return []httpx.Route{
		httpx.GET("/users", c.Hello).
			Tag("users").
			Describe("Users hello route").
			WithResponse(httpx.WithResponse[UsersResponseDTO](200)),
	}
}
```

And `cmd/main.go` shows everything the app loads:

```go
app := core.New(appConfig)

app.Use(starter.NewModule(appLogger))
app.Use(users.NewModule(appLogger))
```

## Coming from another backend framework

| You are used to | In Keel |
|---|---|
| Module decorators or providers | A module struct registered with `app.Use(...)` |
| Annotated controllers | `Routes()` returning `httpx.GET(...)` |
| A dependency injection container | Constructors: `NewUsersService(...)` |
| Validation annotations on DTOs | Structs with `validate` tags |
| A separate Swagger plugin | Built in, served at `/docs` |
| Guards or auth middleware | `keel generate guard auth` |

## When to use Keel, and when not to

**Use it if** you are building a REST API that several people will maintain, you
want one agreed structure from day one, or you come from a full backend
framework and miss that structure in Go.

**Use something else if:**

- You only need a router: `net/http`, Chi, Gin or Echo are smaller choices.
- You need `net/http` handlers and middleware everywhere: Keel runs on
  [Fiber](https://gofiber.io), which is built on `fasthttp`.
- You need a large community and years of track record: Keel is young.

"No magic" does not mean no reflection. Keel uses it to load configuration,
validate input and build OpenAPI schemas. Your routes and dependencies stay
explicit.

## Commands

| Command | What it does |
|---|---|
| `keel new <name>` | Create a project |
| `keel init` | Add Keel to an existing Go project |
| `keel generate <type> <name>` | Generate a module, service, controller, repository, middleware, guard, scheduler, event, checker or hook |
| `keel add <addon>` | Install an addon: `gorm`, `mongo`, `redis`, `jwt`, `oauth`, `mail`, `cron`, `otel`, `devpanel` |
| `keel run <script>` | Run a script from `keel.toml`: `dev`, `build`, `test`, `lint` |
| `keel doctor` | Check the project for problems |
| `keel upgrade` | Update the CLI |

Full reference: [docs.keel-go.dev/en/cli/overview](https://docs.keel-go.dev/en/cli/overview/)

## Project structure

```text
my-app/
├── cmd/
│   └── main.go                  # everything the app loads
├── internal/
│   └── modules/
│       └── users/
│           ├── users_module.go
│           ├── users_controller.go
│           ├── users_service.go
│           ├── users_dto.go
│           ├── users_entity.go
│           └── *_test.go
├── application.properties       # app configuration
├── .env                         # values for the placeholders above
├── keel.toml                    # project metadata and scripts
└── go.mod
```

## Telemetry

The CLI sends anonymous usage data: command name, version, OS and architecture,
Go version and a random install ID. Turn it off with `keel telemetry disable` or
`KEEL_TELEMETRY=off`.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for setup and repository-specific rules.
The base workflow, commit conventions, and community standards live in [ss-community](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md).

## Community

- 💬 **Questions and chat:** [SliceSoft Discord](https://discord.gg/JTTXyX5cEQ), channel `#help`
- 🐛 **Bugs, ideas and proposals:** [open an issue](https://github.com/slice-soft/keel/issues/new/choose)
- 📜 **Governance:** the rules for every SliceSoft project live in [ss-community](https://github.com/slice-soft/ss-community). Key documents:

| Document | |
|---|---|
| [CONTRIBUTING.md](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md) | Workflow, commit conventions, and PR guidelines |
| [GOVERNANCE.md](https://github.com/slice-soft/ss-community/blob/main/GOVERNANCE.md) | Decision-making, roles, and release process |
| [CODE_OF_CONDUCT.md](https://github.com/slice-soft/ss-community/blob/main/CODE_OF_CONDUCT.md) | Community standards |
| [VERSIONING.md](https://github.com/slice-soft/ss-community/blob/main/VERSIONING.md) | SemVer policy and breaking changes |
| [SECURITY.md](https://github.com/slice-soft/ss-community/blob/main/SECURITY.md) | How to report vulnerabilities |
| [MAINTAINERS.md](https://github.com/slice-soft/ss-community/blob/main/MAINTAINERS.md) | Active maintainers |

## License

MIT License - see [LICENSE](LICENSE) for details.

## Links

- Website: [keel-go.dev](https://keel-go.dev)
- Examples: [github.com/slice-soft/ss-keel-examples](https://github.com/slice-soft/ss-keel-examples)
- Documentation: [docs.keel-go.dev](https://docs.keel-go.dev)

---

Made by [SliceSoft](https://slicesoft.dev) — Colombia 💙
