package new

import (
	"fmt"

	"github.com/spf13/cobra"
)

var withoutStarterModule bool
var withFolderStructure bool
var yesFlag bool
var noAirFlag bool
var noEnvFlag bool
var noGitFlag bool
var noInstallFlag bool

var collectProjectSetupFn = collectProjectSetup
var scaffoldProjectFn = scaffoldProject
var runPostSetupFn = runPostSetup

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "new [project-name]",
		Aliases: []string{"n"},
		Short:   "Create a new Keel project",
		Args:    cobra.MaximumNArgs(1),
		RunE:    runNew,
	}

	cmd.Flags().BoolVar(
		&withoutStarterModule,
		"without-starter-module",
		false,
		"Skip creating the default 'starter' module (for advanced users)",
	)

	cmd.Flags().BoolVar(
		&withFolderStructure,
		"with-folder-structure",
		false,
		"Use a more opinionated folder structure with separate directories for middleware, guards, scheduler, checkers, events, and hooks (instead of a flat 'internal' directory)",
	)

	cmd.Flags().BoolVarP(
		&yesFlag,
		"yes",
		"y",
		false,
		"Skip interactive prompts and use defaults",
	)

	cmd.Flags().BoolVar(&noAirFlag, "no-air", false, "Do not use Air: keel run dev uses go run, without live reload")
	cmd.Flags().BoolVar(&noEnvFlag, "no-env", false, "Do not create .env files")
	cmd.Flags().BoolVar(&noGitFlag, "no-git", false, "Do not initialize a git repository")
	cmd.Flags().BoolVar(&noInstallFlag, "no-install", false, "Do not run go mod tidy")
	return cmd
}

func runNew(cmd *cobra.Command, args []string) error {
	printWelcome()

	setup, err := collectProjectSetupFn(args)
	if err != nil {
		return err
	}

	if err := scaffoldProjectFn(setup); err != nil {
		return err
	}

	saveLocation(setup.location)
	runPostSetupFn(setup)
	printProjectReady(setup)
	return nil
}

func printWelcome() {
	fmt.Println()
	fmt.Println("Welcome to Keel!")
	fmt.Println()
}

func printProjectReady(setup projectSetup) {
	fmt.Printf("\n  ✅ Project '%s' ready!\n\n  Next steps:\n    cd %s\n", setup.appName, setup.appName)
	if !setup.installDeps {
		fmt.Println("    go mod tidy")
	}
	fmt.Print("    keel run dev\n\n")
}
