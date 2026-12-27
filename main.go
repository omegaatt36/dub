package main

import (
	"embed"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/omegaatt36/dub/app"
	"github.com/omegaatt36/dub/internal/adapter/fs"
	"github.com/omegaatt36/dub/internal/adapter/regex"
	"github.com/omegaatt36/dub/internal/service"
)

// The frontend is embedded straight from web/ so a fresh clone builds with no
// generated copy of the tree.
//
// Only the HTML shell and the static tree are embedded. web/template holds the
// templ sources and their generated Go files, and the asset server serves
// whatever the fs.FS contains, so embedding that directory would publish the
// application source at /template/page_templ.go.
//
// The asset server roots the fs.FS at the directory holding index.html, so "/"
// resolves to web/index.html and "/static/..." to web/static/... without any
// further wiring.
var (
	//go:embed web/index.html
	//go:embed all:web/static
	assets embed.FS
)

// dropTargetAttribute is the HTML attribute the frontend marks its drop zones
// with. Wails echoes it back on the drop event, and its value is what the drop
// means.
const dropTargetAttribute = "data-file-drop-target"

var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

type folderOpener struct {
	mu      sync.Mutex
	pending string
	send    func(string)
}

func (o *folderOpener) open(path string) {
	abs, err := filepath.Abs(path)
	if path == "" || err != nil {
		return
	}
	abs = filepath.Clean(abs)
	stat, err := os.Stat(abs) //nolint:gosec // G703: desktop app intentionally opens user-selected local directories.
	if err != nil || !stat.IsDir() {
		return
	}
	o.mu.Lock()
	send := o.send
	if send == nil {
		o.pending = abs
	}
	o.mu.Unlock()
	if send != nil {
		send(abs)
	}
}

func (o *folderOpener) ready(send func(string)) {
	o.mu.Lock()
	path := o.pending
	o.pending = ""
	o.send = send
	o.mu.Unlock()
	if path != "" {
		send(path)
	}
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	fileSystem := &fs.OSFileSystem{}
	patternMatcher := &regex.Engine{}

	scanner := service.NewScannerService(fileSystem)
	pattern := service.NewPatternService(patternMatcher)
	renamer := service.NewRenamerService(fileSystem)

	opts := []app.Option{app.WithDirectoryPicker(pickDirectory)}
	if home, err := os.UserHomeDir(); err == nil {
		opts = append(opts, app.WithHomeDir(home))
	}
	dub := app.NewApp(fileSystem, scanner, pattern, renamer, opts...)

	folders := &folderOpener{}
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		folders.open(os.Args[1])
	}
	api := http.NewServeMux()
	api.Handle("/", dub.GetHandler())
	var mainWin *application.WebviewWindow
	desktop := application.New(application.Options{
		Name:        "Dub",
		Description: "Batch File Renamer",
		Assets: application.AssetOptions{
			Handler:        newAssetHandler(api),
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			ApplicationID: "com.omegaatt36.dub",
			ProgramName:   "dub",
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.omegaatt36.dub",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if mainWin != nil {
					mainWin.UnMinimise()
					mainWin.Show()
					mainWin.Focus()
				}
				if dir := secondInstanceDirectory(data.Args, data.WorkingDir); dir != "" {
					folders.open(dir)
				}
			},
		},
		OnShutdown: func() {
			dub.WaitForIdle()
		},
		PanicHandler: func(details *application.PanicDetails) {
			slog.Error("application panic", "error", details.Error, "stack", details.StackTrace)
		},
	})

	win := desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Dub",
		Width:  1400,
		Height: 900,
		// Below this the three panes and the naming tabs no longer fit.
		MinWidth:       960,
		MinHeight:      600,
		URL:            "/",
		EnableFileDrop: true,
	})
	mainWin = win
	desktop.Menu.SetApplicationMenu(buildApplicationMenu(desktop, win))

	desktop.Event.OnApplicationEvent(events.Common.ApplicationOpenedWithFile, func(event *application.ApplicationEvent) {
		folders.open(event.Context().Filename())
	})
	api.HandleFunc("POST /api/desktop-ready", func(w http.ResponseWriter, _ *http.Request) {
		folders.ready(func(path string) { win.ExecJS(nativeDropScript([]string{path}, app.DropTargetScan)) })
		w.WriteHeader(http.StatusNoContent)
	})

	// Wails supplies native paths, but the page must save its pending manual
	// edits before the server decides whether opening a folder discards them.
	// Forward the drop to the page rather than changing application state here.
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		if len(files) == 0 {
			return
		}

		target := ""
		if details := e.Context().DropTargetDetails(); details != nil {
			target = details.Attributes[dropTargetAttribute]
		}

		win.ExecJS(nativeDropScript(files, target))
	})

	err := desktop.Run()
	if err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

// nativeDropScript uses JSON encoding so quotes, newlines, and script-like
// filenames remain data rather than executable JavaScript.
func nativeDropScript(paths []string, target string) string {
	payload, err := json.Marshal(struct {
		Paths  []string `json:"paths"`
		Target string   `json:"target"`
	}{Paths: paths, Target: target})
	if err != nil {
		// This payload only contains strings, so Marshal cannot fail.
		panic(err)
	}
	return "window.dubDropFiles(" + string(payload) + ")"
}

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'"

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func secondInstanceDirectory(args []string, workingDir string) string {
	if len(args) <= 1 {
		return ""
	}
	for _, arg := range args[1:] {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		if !filepath.IsAbs(arg) && workingDir != "" {
			return filepath.Clean(filepath.Join(workingDir, arg))
		}
		return filepath.Clean(arg)
	}
	return ""
}

func buildApplicationMenu(desktop *application.App, win *application.WebviewWindow) *application.Menu {
	menu := desktop.Menu.New()
	if runtime.GOOS == "darwin" {
		appMenu := menu.AddSubmenu("Dub")
		appMenu.Add("About Dub").OnClick(func(*application.Context) {
			if win != nil {
				win.ExecJS("window.dubAbout()")
			}
		})
		appMenu.AddSeparator()
		appMenu.AddRole(application.Hide)
		appMenu.AddRole(application.HideOthers)
		appMenu.AddRole(application.ShowAll)
		appMenu.AddSeparator()
		appMenu.AddRole(application.Quit)
	}
	fileMenu := menu.AddSubmenu("File")
	fileMenu.Add("Open Folder...").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
		if win != nil {
			win.ExecJS("window.selectDirectory()")
		}
	})
	fileMenu.AddSeparator()
	fileMenu.AddRole(application.CloseWindow)
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)
	return menu
}

// newAssetHandler composes everything the webview can ask for: the embedded
// frontend at the root, and the HTMX API under /api/. ServeMux matches the
// longer /api/ pattern first, so the two never depend on registration order.
func newAssetHandler(api http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/update/", app.UpdateHandler(app.BuildInfo{Version: version, Commit: commit, BuildDate: buildDate}, func(url string) error {
		return application.Get().Browser.OpenURL(url)
	}))
	mux.Handle("/api/", api)
	mux.Handle("/", application.BundledAssetFileServer(assets))
	cop := http.NewCrossOriginProtection()
	_ = cop.AddTrustedOrigin("wails://localhost")
	_ = cop.AddTrustedOrigin("wails://wails.localhost")
	return withSecurityHeaders(cop.Handler(mux))
}

// pickDirectory shows the platform directory chooser. Wails serves the dialog
// synchronously over the calling goroutine, which is why it runs from the HTTP
// handler goroutine and never while the app state lock is held.
func pickDirectory() (string, error) {
	return application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "Select Directory",
		CanChooseDirectories: true,
		CanChooseFiles:       false,
	}).PromptForSingleSelection()
}
