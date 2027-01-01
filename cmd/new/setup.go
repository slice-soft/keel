package new

import (
	"fmt"
	"os"
)

var promptLocationFn = promptLocation
var promptYesNoFn = promptYesNo

func collectProjectSetup(args []string) (projectSetup, error) {
	appName, err := resolveProjectName(args)
	if err != nil {
		return projectSetup{}, err
	}
	if _, err := os.Stat(appName); err == nil {
		return projectSetup{}, fmt.Errorf("directory '%s' already exists", appName)
	}

	setup := projectSetup{
		appName:              appName,
		useEnv:               !noEnvFlag,
		initGit:              !noGitFlag,
		installDeps:          !noInstallFlag,
		withoutStarterModule: withoutStarterModule,
		withFolderStructure:  withFolderStructure,
	}

	location := loadLocation()
	switch {
	case !yesFlag:
		if location == "" {
			location = firstLocation
		}
		if location, err = promptLocationFn(appName, location); err != nil {
			return projectSetup{}, err
		}
		setup.location = location
		setup.moduleName = modulePath(location, appName)
	case location != "":
		setup.moduleName = modulePath(location, appName)
	default:
		setup.moduleName = defaultModulePath(appName)
		setup.skipInitialCommit = true
		printPlaceholderWarning(setup)
	}
	fmt.Printf("  Module: %s\n", setup.moduleName)

	if setup.useAir, err = resolveAir(); err != nil {
		return projectSetup{}, err
	}
	setup.includeAirConfig = setup.useAir
	return setup, nil
}

func printPlaceholderWarning(setup projectSetup) {
	fmt.Println("  ⚠  --yes does not know your username yet, so the module path is a placeholder.")
	fmt.Println("  ⚠  Replace it in go.mod and in the imports before you publish the project.")
	if setup.initGit {
		fmt.Println("  ⚠  The initial git commit will be skipped.")
	}
}
