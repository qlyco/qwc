package cli

import (
	"errors"
	"flag"
	"fmt"

	"github.com/qlyco/qwc/core"
	"github.com/qlyco/qwc/internal/resources"
)

func Run(arguments []string, version string, plugins ...core.Plugin) error {
	if len(arguments) == 0 {
		fmt.Println(resources.UsageText)
		return nil
	}

	command := arguments[0]
	options := arguments[1:]
	err := runCommand(command, options, version, plugins)

	if errors.Is(err, flag.ErrHelp) {
		return nil
	}

	return err
}

func runCommand(command string, options []string, version string, plugins []core.Plugin) error {
	switch command {
	case resources.CommandInit:
		return runInit(options)
	case resources.CommandBuild:
		return runBuild(options, plugins)
	case resources.CommandServe:
		return runServe(options, plugins)
	case resources.CommandVersion:
		fmt.Println(versionText(version))
		return nil
	case resources.CommandHelp, resources.HelpShortFlag, resources.HelpLongFlag:
		fmt.Println(resources.UsageText)
		return nil
	default:
		return fmt.Errorf(resources.ErrUnknownCommand, command)
	}
}
