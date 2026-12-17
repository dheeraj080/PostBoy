// Package tui implements PostBoy's Bubble Tea terminal UI.
package tui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dheeraj080/PostBoy/internal/collection"
	"github.com/dheeraj080/PostBoy/internal/config"
	"github.com/dheeraj080/PostBoy/internal/httpclient"
	"github.com/dheeraj080/PostBoy/internal/secrets"
	"github.com/dheeraj080/PostBoy/internal/store"
)

const historyLoadLimit = 100

type requestTab int

const (
	reqTabParams requestTab = iota
	reqTabAuth
	reqTabHeaders
	reqTabBody
)

type responseTab int

const (
	resTabBody responseTab = iota
	resTabHeaders
)

type focusArea int

const (
	focusURL focusArea = iota
	focusReqTabs
	focusReqContent
	focusResTabs
	focusResContent
)

var focusOrder = []focusArea{focusURL, focusReqTabs, focusReqContent, focusResTabs, focusResContent}

type modalKind int

const (
	modalNone modalKind = iota
	modalHistory
	modalSecrets
	modalEnv
	modalHelp
	modalCollections
	modalSave
	modalImport
)

type secretStage int

const (
	secretList secretStage = iota
	secretEnterName
	secretEnterValue
)

// Options configures the UI.
type Options struct {
	// Dir overrides the data directory (defaults to config.Dir()).
	Dir string
	// Version is shown in the help screen.
	Version string
	// ExportDir is where collection exports are written (default: cwd).
	ExportDir string
	// Demo loads a canned request/response on startup instead of reading
	// config, keychain and database from disk. Used by --demo and the
	// golden test.
	Demo bool
}

// Model is the root Bubble Tea model.
type Model struct {
	opts   Options
	keys   keyMap
	client *httpclient.Client

	// Request editor.
	method        string
	urlInput      textinput.Model
	bodyInput     textarea.Model
	headers       kvList
	params        kvList
	auth          authEditor
	bodyMode      config.BodyMode
	form          kvList
	bodyFileInput textinput.Model

	// Saved requests.
	collections   []collection.Collection
	origin        *config.Origin // saved request the editor is linked to
	requestName   string
	savedSnapshot config.Request // baseline for dirty tracking
	confirmNew    bool           // Alt+N pressed once with unsaved changes

	// Response view.
	resp         responseView
	viewport     viewport.Model
	respBody     string
	respHeaders  string
	respSize     int
	responseTime time.Duration
	statusCode   int
	lastTarget   string

	// Configuration and services.
	cfg         config.Config
	dir         string
	secrets     *secrets.Store
	store       *store.Store
	ready       bool
	timeout     time.Duration
	envIndex    int
	lastTimeout time.Duration

	// In-flight request.
	loading   bool
	reqID     int
	cancelReq context.CancelFunc

	// Layout and focus.
	reqTab     requestTab
	resTab     responseTab
	focus      focusArea
	termWidth  int
	termHeight int

	// Status bar.
	status    string
	statusErr bool

	// Modals.
	modal         modalKind
	history       []store.HistoryRecord
	historyCursor int
	secretStage   secretStage
	secretCursor  int
	secretName    string
	secretInput   textinput.Model
	secretIsSet   map[string]bool

	colCursor    int
	colExpanded  map[string]bool
	colInputMode colInputMode
	colInput     textinput.Model
	colConfirm   colConfirm
	saveStage    saveStage
	saveName     string
	saveCursor   int

	envView          int // environment shown in the editor
	envVars          kvList
	envInputMode     envInputMode
	envInput         textinput.Model
	envConfirmDelete bool

	importInput   textinput.Model
	importConfirm bool
}

// New returns the initial model. Services (config, keychain, database) are
// loaded asynchronously from Init.
func New(opts Options) Model {
	ti := textinput.New()
	ti.Placeholder = "https://api.example.com/users"
	ti.CharLimit = 4096
	ti.Prompt = ""
	ti.TextStyle = urlInputTextStyle
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(textSecondary)
	ti.Focus()

	bi := textarea.New()
	bi.Placeholder = "{\n  \"key\": \"value\"\n}"
	bi.Prompt = ""
	bi.ShowLineNumbers = false
	bi.CharLimit = 0
	bi.MaxHeight = 0
	bi.FocusedStyle.CursorLine = lipgloss.NewStyle()
	bi.BlurredStyle.CursorLine = lipgloss.NewStyle()
	bi.FocusedStyle.Placeholder = lipgloss.NewStyle().Foreground(textSecondary)

	si := textinput.New()
	si.CharLimit = 4096

	m := Model{
		opts:          opts,
		keys:          defaultKeyMap(),
		client:        httpclient.New(),
		method:        "GET",
		urlInput:      ti,
		bodyInput:     bi,
		headers:       newKVList(":", "header"),
		params:        newKVList("=", "parameter"),
		auth:          newAuthEditor(),
		bodyMode:      config.BodyRaw,
		form:          newFormList(),
		bodyFileInput: newBodyFileInput(),
		viewport:      viewport.New(0, 0),
		resp:          responseView{input: newRespInput()},
		secretInput:   si,
		colInput:      newColInput(),
		colExpanded:   map[string]bool{},
		envVars:       newEnvVarList(),
		envInput:      newEnvInput(),
		importInput:   newImportInput(),
		focus:         focusURL,
		reqTab:        reqTabBody,
		resTab:        resTabBody,
		status:        "Initializing...",
	}
	m.applyConfig(config.Default(), nil)
	m.viewport.Style = lipgloss.NewStyle().Foreground(textPrimary).Background(darkBg)
	if opts.Demo {
		m.applyDemo()
	}
	return m
}

// Close persists the draft and releases resources (cancels in-flight
// requests, closes the DB).
func (m Model) Close() {
	if m.cancelReq != nil {
		m.cancelReq()
	}
	if m.ready {
		_ = m.persistConfig()
	}
	if m.store != nil {
		_ = m.store.Close()
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	if m.opts.Demo {
		// Demo mode never touches the filesystem: the fixture is already in
		// the model, and there is no cursor blink to keep output stable.
		return nil
	}
	return tea.Batch(textinput.Blink, loadServices(m.opts.Dir))
}

type servicesMsg struct {
	secrets     *secrets.Store
	store       *store.Store
	history     []store.HistoryRecord
	cfg         config.Config
	collections []collection.Collection
	dir         string
	warn        string
}

func loadServices(dir string) tea.Cmd {
	return func() tea.Msg {
		if dir == "" {
			dir = config.Dir()
		}
		var warns []string

		cfg, err := config.Load(dir)
		if err != nil {
			warns = append(warns, "config: "+err.Error())
		}

		cols, err := collection.Load(dir)
		if err != nil {
			warns = append(warns, "collections: "+err.Error())
		}

		sec := secrets.New()
		if !sec.Persistent() {
			warns = append(warns, "OS keychain unavailable: secrets will NOT persist after exit")
		}

		st, err := store.Open(dir)
		if err != nil {
			warns = append(warns, "storage: "+err.Error())
		}
		var hist []store.HistoryRecord
		if st != nil {
			if hist, err = st.LoadHistory(historyLoadLimit); err != nil {
				warns = append(warns, "history: "+err.Error())
			}
		}
		return servicesMsg{secrets: sec, store: st, history: hist, cfg: cfg, collections: cols, dir: dir, warn: strings.Join(warns, "; ")}
	}
}

// applyConfig loads settings and the draft. The draft's origin is kept only
// if the saved request still exists in cols.
