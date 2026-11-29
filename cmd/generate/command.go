package generate

import "github.com/spf13/cobra"

var (
	transactionalModule bool
	useMongoPersistence bool
	useGormPersistence  bool
	inMain              bool
)

var executeFn = execute

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "generate [type] [name]",
		Aliases: []string{"g"},
		Short:   "Generate Keel components",
		Long: `Generate a Keel component and wire it into cmd/main.go.

Types (alias):
  module (m, mod)       internal/modules/<name>/ — controller, service, DTOs, tests
  service (s, svc)      <name> or <module>/<name>
  controller (c, ctrl)  <name> or <module>/<name>; --in-main for an inline route
  repository (r, repo)  <module>/<name>; with --gorm or --mongo
  middleware (mw)       internal/middleware/
  guard (gd)            internal/guards/
  scheduler (sch)       internal/scheduler/
  event (ev)            internal/events/
  checker (chk)         internal/checkers/
  hook (hk)             internal/hooks/`,
		Example: `  keel generate module users --gorm
  keel g service users/validate-email
  keel g guard auth`,
		Args: cobra.ExactArgs(2),
		RunE: runGenerate,
	}

	cmd.Flags().BoolVar(&transactionalModule, "transactional", false, "Generate module without controllers (transaction/background module)")
	cmd.Flags().BoolVar(&useMongoPersistence, "mongo", false, "Generate a Mongo-backed repository for the module or repository")
	cmd.Flags().BoolVar(&useGormPersistence, "gorm", false, "Generate a GORM-backed repository for the module or repository")
	cmd.Flags().BoolVar(&inMain, "in-main", false, "For standalone controller: generate routes directly in cmd/main.go")

	return cmd
}

func runGenerate(cmd *cobra.Command, args []string) error {
	opts := Options{
		TransactionalModule: transactionalModule,
		UseMongoPersistence: useMongoPersistence,
		UseGormPersistence:  useGormPersistence,
		ControllerInMain:    inMain,
	}
	return executeFn(args[0], args[1], opts)
}
