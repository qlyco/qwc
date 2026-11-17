package cli

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/qlyco/qwc/core"
	"github.com/qlyco/qwc/internal/resources"
)

func runServe(options []string, plugins []core.Plugin) error {
	flags := flag.NewFlagSet(resources.CommandServe, flag.ContinueOnError)
	port := flags.Int(resources.FlagPort, resources.DefaultPort, resources.FlagPortHelp)
	siteURL := flags.String(resources.FlagURL, "", resources.FlagURLHelp)
	err := parseOptions(flags, options)

	if err != nil {
		return err
	}

	address, err := parseAddress(*siteURL)

	if err != nil {
		return err
	}

	if *port < resources.LowestPort || *port > resources.HighestPort {
		return fmt.Errorf(resources.ErrInvalidPort, *port)
	}

	siteComposer, err := newComposer(address, plugins)

	if err != nil {
		return err
	}

	basePath := siteComposer.Address().Path

	if !strings.HasSuffix(basePath, resources.RootPath) {
		basePath += resources.RootPath
	}

	host := fmt.Sprintf(resources.LocalHostFormat, *port)
	localAddress := &url.URL{Scheme: resources.LocalScheme, Host: host, Path: basePath}

	openSite := func() (*core.Composer, error) {
		return newComposer(localAddress, plugins)
	}

	listener, err := net.Listen(resources.NetworkTCP, host)

	if err != nil {
		return err
	}

	rebuild(openSite)
	fmt.Printf(resources.ServeStartFormat, localAddress)
	go waitForRebuilds(openSite)
	return http.Serve(listener, siteHandler(basePath))
}

func siteHandler(basePath string) http.Handler {
	files := http.StripPrefix(strings.TrimSuffix(basePath, resources.RootPath), http.FileServer(http.Dir(resources.OutputDir)))
	baseURL := (&url.URL{Path: basePath}).EscapedPath()

	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestPath := request.URL.Path

		if strings.HasPrefix(requestPath, basePath) {
			files.ServeHTTP(writer, request)
			return
		}

		if requestPath == resources.RootPath || requestPath+resources.RootPath == basePath {
			http.Redirect(writer, request, baseURL, http.StatusFound)
			return
		}

		http.NotFound(writer, request)
	})
}

func waitForRebuilds(openSite func() (*core.Composer, error)) {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		if strings.ToLower(strings.TrimSpace(scanner.Text())) == resources.RebuildCommand {
			fmt.Println(resources.RebuildStartText)
			rebuild(openSite)
		}
	}

	err := scanner.Err()

	if err != nil {
		fmt.Fprintf(os.Stderr, resources.InputFailedFormat, err)
	}
}

func rebuild(openSite func() (*core.Composer, error)) {
	composer, err := openSite()

	if err != nil {
		fmt.Printf(resources.BuildFailedFormat, err)
		return
	}

	err = build(composer)

	if err != nil {
		fmt.Printf(resources.BuildFailedFormat, err)
	}
}
