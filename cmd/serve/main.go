package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/KimMachineGun/automemlimit/memlimit"

	"github.com/dotwaffle/podsim"
	"github.com/dotwaffle/podsim/internal/project"
	"github.com/dotwaffle/podsim/internal/session"
	"github.com/dotwaffle/podsim/internal/telemetry"
)

func main() {
	configureMemoryLimit()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, runInput{args: os.Args[1:]})
	stop()
	if code := exitCode(slog.Default(), err); code != 0 {
		os.Exit(code)
	}
}

// errFlags marks an error from the command-line flags.
var errFlags = errors.New("parse flags")

// exitCode returns the exit status for the error from run. It keeps the
// statuses of flag.ExitOnError: 0 after -h and 2 after a bad flag. The flag
// set already printed the usage text in both cases. For any other error,
// exitCode logs the error and returns 1.
func exitCode(logger *slog.Logger, err error) int {
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errFlags):
		return 2
	default:
		logger.Error("Serve prototype", slog.Any("error", err))
		return 1
	}
}

func configureMemoryLimit() {
	limit, err := memlimit.Set()
	if err != nil {
		slog.Warn("Automatic memory limit unavailable", slog.Any("error", err))
		return
	}
	slog.Info("Configured Go memory limit", slog.Int64("bytes", limit))
}

// runInput holds the command-line arguments for run, without the program
// name. If ready is not nil, run calls it with the bound application address
// after it opens the listeners and before it serves requests.
type runInput struct {
	args  []string
	ready func(addr string)
	// newTelemetry overrides provider construction in lifecycle tests.
	newTelemetry func(context.Context, string, func() session.Metrics) (*telemetry.Provider, error)
}

// run parses the flags in input.args. Then it serves the browser files and
// the session until ctx is done or a server fails. When ctx is done, run
// stops the session, drains the servers and returns nil. With -state, run
// restores the saved session at startup, saves it while it serves, and
// saves it a last time after the clock stops, or when startup fails after
// the restore. When ctx is done while run restores the saved session, run
// returns nil and does not serve. A bad flag gives an error that wraps
// errFlags. -h gives an error that wraps errFlags and flag.ErrHelp. In both
// cases the flag set already printed the usage text to standard error. run
// never exits the process.
func run(ctx context.Context, input runInput) error {
	flags, err := parseServeFlags(input.args)
	if err != nil {
		return err
	}
	files, err := browserFiles(flags.directory)
	if err != nil {
		return err
	}
	build := buildIDOrRandom(slog.Default(), files)
	flags.options = append(flags.options, session.WithLogger(slog.Default()), session.WithBuildID(build), session.WithPresets(presetGenerators()))
	loaded, options, err := loadStartProject(flags.projectPath, flags.options)
	if err != nil {
		return err
	}
	shared, closeStore, err := openSession(ctx, openInput{
		project: loaded, stateURL: flags.stateURL, logger: slog.Default(), options: options,
	})
	if err != nil {
		// NewFromStore stops when ctx ends during the read of the saved
		// state. This is a clean stop, as it is in runServers.
		if ctx.Err() != nil {
			logStartupStop(err)
			return nil
		}
		return err
	}
	defer func() {
		if closeErr := closeStore(); closeErr != nil {
			slog.Warn("Close session state store", slog.Any("error", closeErr))
		}
	}()
	// Until the clock starts, the session does not change and no client
	// sees it. When run fails before that, it saves the state as final. The
	// failed start then does not count as a restore, and repeated failed
	// starts do not reject the saved state with reason restore_loop.
	clockStarted := false
	defer func() {
		if !clockStarted && flags.stateURL != "" {
			shared.Close()
			saveFinal(ctx, shared, slog.Default())
		}
	}()
	if cancelErr := ctx.Err(); cancelErr != nil {
		logStartupStop(cancelErr)
		return nil
	}
	newTelemetry := input.newTelemetry
	if newTelemetry == nil {
		newTelemetry = telemetry.New
	}
	telemetryProvider, err := newTelemetry(ctx, buildVersion(), shared.Metrics)
	if err != nil {
		if ctx.Err() != nil {
			logStartupStop(err)
			return nil
		}
		return err
	}
	defer func() {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := telemetryProvider.Shutdown(shutdown); err != nil {
			slog.Warn("Shut down telemetry", slog.Any("error", err))
		}
	}()
	servers := newServers(flags, telemetryProvider.HTTPHandler(shared.HandlerFS(files)))
	if err := openListeners(ctx, servers); err != nil {
		return err
	}
	if input.ready != nil {
		input.ready(servers[0].listener.Addr().String())
	}
	slog.Info("Open Podsim in your browser", slog.String("url", "http://"+servers[0].logAddress()), slog.String("build", build))
	if flags.pprofAddress != "" {
		slog.Info("Enabled pprof", slog.String("address", servers[1].logAddress()))
	}
	clockStarted = true
	return serveSession(ctx, serveSessionInput{shared: shared, servers: servers, saveState: flags.stateURL != ""})
}

// serveFlags holds the command-line flags of run. options holds the session
// options that come from the flags.
type serveFlags struct {
	address, directory, pprofAddress, projectPath, stateURL string
	options                                                 []session.Option
}

// parseServeFlags parses args. A bad flag or a bad flag value gives an error
// that wraps errFlags.
func parseServeFlags(args []string) (serveFlags, error) {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	address := flags.String("addr", "127.0.0.1:8080", "HTTP listen address")
	directory := flags.String("dir", "", "Browser build directory; overrides embedded assets")
	pprofAddress := flags.String("pprof-addr", "", "Separate pprof listen address; disabled when empty")
	geocodingURL := flags.String("geocoding-url", "https://nominatim.openstreetmap.org/search", "Nominatim-compatible search URL; empty disables place search")
	projectPath := flags.String("project", "", "Project JSON file to load and save")
	publicOrigin := flags.String("public-origin", "", "Canonical public HTTP or HTTPS origin for commands and streams")
	stateURL := flags.String("state", "", "Bucket URL for the saved session state, for example file:///var/lib/podsim. Off when empty.")
	if err := flags.Parse(args); err != nil {
		return serveFlags{}, fmt.Errorf("%w: %w", errFlags, err)
	}
	originOption, err := session.WithPublicOrigin(*publicOrigin)
	if err != nil {
		return serveFlags{}, fmt.Errorf("%w: %w", errFlags, err)
	}
	geocodingOption, err := session.WithGeocodingURL(*geocodingURL)
	if err != nil {
		return serveFlags{}, fmt.Errorf("%w: %w", errFlags, err)
	}
	return serveFlags{
		address: *address, directory: *directory, pprofAddress: *pprofAddress, projectPath: *projectPath, stateURL: *stateURL,
		options: []session.Option{originOption, geocodingOption},
	}, nil
}

// loadStartProject returns the project at path and options with a saver for
// that path. An empty path gives no project and options unchanged.
func loadStartProject(path string, options []session.Option) (*session.CheckedProject, []session.Option, error) {
	if path == "" {
		return nil, options, nil
	}
	cleanProjectTemps(filepath.Dir(path))
	loaded, err := loadProject(path)
	if err != nil {
		return nil, nil, err
	}
	return &loaded, append(options, session.WithProjectSaver(func(config project.Config) error {
		return saveProject(path, config)
	})), nil
}

// cleanProjectTemps removes stale temporary project files left in directory by
// a prior crashed save.
func cleanProjectTemps(directory string) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasPrefix(name, ".podsim-project-") && strings.HasSuffix(name, ".tmp") {
			if err := os.Remove(filepath.Join(directory, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				slog.Warn("Remove stale project temporary file", slog.String("file", name), slog.Any("error", err))
			}
		}
	}
}

// logStartupStop logs a clean stop because ctx ended during startup.
func logStartupStop(err error) {
	slog.Info("Stop during startup", slog.String("cause", "signal"), slog.Any("error", err))
}

// newServers returns the application server with handler, and the pprof
// server when flags has its address.
func newServers(flags serveFlags, handler http.Handler) []namedServer {
	// A command can wait up to 2 s for a state save before its reply. Keep
	// WriteTimeout longer than ReadTimeout plus that wait.
	application := &http.Server{
		Addr:              flags.address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	servers := []namedServer{{name: "application", server: application}}
	if flags.pprofAddress != "" {
		diagnostics := &http.Server{
			Addr:              flags.pprofAddress,
			Handler:           pprofHandler(),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      5 * time.Minute,
			IdleTimeout:       60 * time.Second,
		}
		servers = append(servers, namedServer{name: "pprof", server: diagnostics})
	}
	return servers
}

// serveSessionInput holds the inputs of serveSession. saveState is true when
// the session has a state store.
type serveSessionInput struct {
	shared    *session.Session
	servers   []namedServer
	saveState bool
}

// serveSession runs the clock, the state saver, and the servers until ctx is
// done or a server fails. Then it stops the servers, the streams, the clock,
// and the state saver, in this order.
func serveSession(ctx context.Context, input serveSessionInput) error {
	shared := input.shared
	clockContext, stopClock := context.WithCancel(ctx)
	defer stopClock()
	var clock sync.WaitGroup
	clock.Go(func() { shared.Run(clockContext) })
	saverContext, stopSaver := context.WithCancel(ctx)
	defer stopSaver()
	var saver sync.WaitGroup
	if input.saveState {
		saver.Go(func() { shared.RunStateSaver(saverContext, stateSaveInterval) })
	}
	serveErr := runServers(ctx, serveInput{servers: input.servers, stopping: func() {
		shared.Close()
		stopClock()
	}})
	streamShutdown, stopStreams := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	if err := shared.WaitStreams(streamShutdown); err != nil {
		serveErr = errors.Join(serveErr, err)
	}
	stopStreams()
	clockStopped := waitFor(waitInput{group: &clock, name: "Simulation clock", timeout: 5 * time.Second, logger: slog.Default()})
	if input.saveState {
		stopStateSaving(ctx, stopInput{
			session: shared, clockStopped: clockStopped, saver: &saver, stopSaver: stopSaver, logger: slog.Default(),
		})
	}
	return serveErr
}

// waitInput names a goroutine group for the log and limits the wait for it.
// logger gets the warning when the wait stops.
type waitInput struct {
	group   *sync.WaitGroup
	name    string
	timeout time.Duration
	logger  *slog.Logger
}

// waitFor waits for input.group. It stops waiting after input.timeout, so a
// blocked goroutine cannot keep the process alive. Then it logs a warning
// with input.name to input.logger. It returns true if the group stopped.
func waitFor(input waitInput) bool {
	done := make(chan struct{})
	go func() {
		input.group.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(input.timeout):
		input.logger.Warn(input.name+" did not stop", slog.Duration("timeout", input.timeout))
		return false
	}
}

// serveInput holds the servers and a hook that runs once before the HTTP drain starts.
type serveInput struct {
	servers  []namedServer
	stopping func()
}

// namedServer is an HTTP server, its name for the logs and the listener that
// it serves.
type namedServer struct {
	name     string
	server   *http.Server
	listener net.Listener
}

// logAddress returns the address for the startup logs. This is the
// configured address. If the configured port is empty or 0, the system picks
// the port, so logAddress returns the bound address.
func (s namedServer) logAddress() string {
	_, port, err := net.SplitHostPort(s.server.Addr)
	if err != nil || (port != "" && port != "0") {
		return s.server.Addr
	}
	return s.listener.Addr().String()
}

// openListeners opens a TCP listener at the Addr of each server and sets the
// listener of that server. If one listener fails, openListeners closes the
// listeners that it opened. Like net.Listen, it ignores the cancellation of
// ctx. Thus a signal during startup gives a clean shutdown, also for an
// address with a host name.
func openListeners(ctx context.Context, servers []namedServer) error {
	var config net.ListenConfig
	listenContext := context.WithoutCancel(ctx)
	for i := range servers {
		// ListenAndServe uses ":http" for an empty address.
		listener, err := config.Listen(listenContext, "tcp", cmp.Or(servers[i].server.Addr, ":http"))
		if err != nil {
			for _, opened := range servers[:i] {
				_ = opened.listener.Close()
			}
			return fmt.Errorf("serve %s HTTP: %w", servers[i].name, err)
		}
		servers[i].listener = listener
	}
	return nil
}

type serverResult struct {
	name string
	err  error
}

// runServers serves until cancellation or the first server failure. Then it
// calls input.stopping once and drains all servers.
func runServers(ctx context.Context, input serveInput) error {
	results := make(chan serverResult, len(input.servers))
	for _, current := range input.servers {
		go func() {
			results <- serverResult{name: current.name, err: current.server.Serve(current.listener)}
		}()
	}
	remaining := len(input.servers)
	var errs []error
	cause := "signal"
	select {
	case result := <-results:
		remaining--
		cause = result.name + " server failed"
		if err := unexpectedServerError(result); err != nil {
			errs = append(errs, err)
		}
	case <-ctx.Done():
	}
	slog.Info("Stop accepting commands", slog.String("cause", cause))
	input.stopping()
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	for _, current := range input.servers {
		if err := current.server.Shutdown(shutdown); err != nil {
			errs = append(errs, fmt.Errorf("shut down %s server: %w", current.name, err))
		}
	}
	for range remaining {
		if err := unexpectedServerError(<-results); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func unexpectedServerError(result serverResult) error {
	if result.err == nil || errors.Is(result.err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("serve %s HTTP: %w", result.name, result.err)
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "devel"
	}
	return info.Main.Version
}

func browserFiles(directory string) (fs.FS, error) {
	if directory == "" {
		if embedded, ok := podsim.WebAssets(); ok {
			return embedded, nil
		}
		directory = "dist"
	}
	files := os.DirFS(directory)
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return nil, fmt.Errorf("build the browser files with mise run web first: %w", err)
	}
	return files, nil
}

func loadProject(path string) (session.CheckedProject, error) {
	file, err := os.Open(path) // #nosec G304 -- The operator selects this local file with -project.
	if err != nil {
		return session.CheckedProject{}, fmt.Errorf("open project %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	return decodeProject(path, file)
}

// decodeProject reads the project at path from r. It reads one byte past
// project.MaxFileBytes and refuses that byte, because a pipe or a growing
// file has no size to check first. The decoder gets a read error after
// the bytes read before it, so a JSON error before the failed read comes
// first, as it does when the decoder reads r itself. The result keeps the
// checks of the validation, so that the session does not prepare the
// network again.
func decodeProject(path string, r io.Reader) (session.CheckedProject, error) {
	data, readErr := io.ReadAll(io.LimitReader(r, project.MaxFileBytes+1))
	if len(data) > project.MaxFileBytes {
		return session.CheckedProject{}, fmt.Errorf("read project %s: file exceeds %d MiB", path, project.MaxFileBytes>>20)
	}
	var source io.Reader = bytes.NewReader(data)
	if readErr != nil {
		source = io.MultiReader(source, failedRead{readErr})
	}
	// Member names match exactly. The other encoding/json rules stay.
	decoder := jsontext.NewDecoder(source, json.DefaultOptionsV1(), jsonv2.MatchCaseInsensitiveNames(false), jsonv2.RejectUnknownMembers(true))
	var config project.Config
	if err := jsonv2.UnmarshalDecode(decoder, &config); err != nil {
		return session.CheckedProject{}, fmt.Errorf("read project %s: %w", path, err)
	}
	if _, err := decoder.ReadToken(); !errors.Is(err, io.EOF) {
		return session.CheckedProject{}, fmt.Errorf("read project %s: expected one JSON value", path)
	}
	checked, err := session.CheckProject(config)
	if err != nil {
		return session.CheckedProject{}, fmt.Errorf("validate project %s: %w", path, err)
	}
	return checked, nil
}

// failedRead is a reader that gives err at each read.
type failedRead struct{ err error }

func (f failedRead) Read([]byte) (int, error) { return 0, f.err }

// saveProject replaces the file at path with the canonical encoding of
// config. project.Validate measures the same encoding (see encodedSize in
// internal/project), and the session state file holds it. Keep the options
// the same. Validate limits this encoding to project.MaxFileBytes with the
// widest demand settings, so a demand change cannot take it past the limit.
// Thus loadProject reads each project that the session saves. The file has
// no newline at the end. A project with the widest demand settings can
// encode to exactly project.MaxFileBytes, and a newline would then take the
// file past the limit.
func saveProject(path string, config project.Config) error {
	directory := filepath.Dir(path)
	file, err := os.CreateTemp(directory, ".podsim-project-*.tmp")
	if err != nil {
		return fmt.Errorf("create project file: %w", err)
	}
	temporary := file.Name()
	remove := true
	defer func() {
		if remove {
			_ = os.Remove(temporary)
		}
	}()
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return fmt.Errorf("set project permissions: %w", err)
	}
	if err := jsonv2.MarshalWrite(file, config, jsonv2.Deterministic(true)); err != nil {
		_ = file.Close()
		return fmt.Errorf("encode project: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync project: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close project: %w", err)
	}
	if err := os.Rename(temporary, path); err != nil {
		return fmt.Errorf("replace project: %w", err)
	}
	remove = false
	if err := syncDirectory(directory); err != nil {
		return fmt.Errorf("sync project directory: %w", err)
	}
	return nil
}

func syncDirectory(path string) error {
	dir, err := os.Open(path) // #nosec G304 -- The directory comes from the operator's -project path.
	if err != nil {
		return err
	}
	syncErr := dir.Sync()
	closeErr := dir.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}
