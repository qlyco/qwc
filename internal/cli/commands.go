package cli

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/url"
	"time"

	"github.com/qlyco/qwc/core"
	"github.com/qlyco/qwc/internal/resources"
)

func newComposer(address *url.URL, plugins []core.Plugin) (*core.Composer, error) {
	composer, err := core.New(resources.SiteDir, address)

	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf(resources.ErrNotQWCSite, err)
	}

	if err != nil {
		return nil, err
	}

	err = composer.RegisterPlugins(plugins...)

	if err != nil {
		return nil, err
	}

	return composer, nil
}

func runInit(options []string) error {
	flags := flag.NewFlagSet(resources.CommandInit, flag.ContinueOnError)
	err := parseOptions(flags, options)

	if err != nil {
		return err
	}

	err = core.Init(resources.SiteDir)

	if err != nil {
		return err
	}

	fmt.Println(resources.InitDoneMessage)
	return nil
}

func runBuild(options []string, plugins []core.Plugin) error {
	flags := flag.NewFlagSet(resources.CommandBuild, flag.ContinueOnError)
	siteURL := flags.String(resources.FlagURL, "", resources.FlagURLHelp)
	err := parseOptions(flags, options)

	if err != nil {
		return err
	}

	address, err := parseAddress(*siteURL)

	if err != nil {
		return err
	}

	composer, err := newComposer(address, plugins)

	if err != nil {
		return err
	}

	return build(composer)
}

func build(composer *core.Composer) error {
	start := time.Now()
	outputPaths, err := composer.BuildSite()

	if err != nil {
		return err
	}

	fmt.Printf(resources.BuildDoneFormat, len(outputPaths), time.Since(start).Round(time.Millisecond))
	return nil
}

func parseOptions(flags *flag.FlagSet, options []string) error {
	err := flags.Parse(options)

	if err != nil {
		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf(resources.ErrUnexpectedArgument, flags.Arg(0))
	}

	return nil
}

func parseAddress(siteURL string) (*url.URL, error) {
	if siteURL == "" {
		return nil, nil
	}

	return core.ParseSiteURL(siteURL)
}
