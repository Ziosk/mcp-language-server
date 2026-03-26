package common

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/internal/logging"
	"github.com/isaacphi/mcp-language-server/internal/lsp"
	"github.com/isaacphi/mcp-language-server/internal/protocol"
	"github.com/isaacphi/mcp-language-server/internal/watcher"
)

// LSPTestConfig defines configuration for a language server test
type LSPTestConfig struct {
	Name             string   // Name of the language server
	Command          string   // Command to run
	Args             []string // Arguments
	WorkspaceDir     string   // Template workspace directory
	InitializeTimeMs int      // Time to wait after initialization in ms
}

// TestSuite contains everything needed for running integration tests
type TestSuite struct {
	Config       LSPTestConfig
	Client       *lsp.Client
	WorkspaceDir string
	TempDir      string
	Context      context.Context
	Cancel       context.CancelFunc
	Watcher      *watcher.WorkspaceWatcher
	initialized  bool
	cleanupOnce  sync.Once
	logFile      string
	t            *testing.T
	LanguageName string
}

// NewTestSuite creates a new test suite for the given language server
func NewTestSuite(t *testing.T, config LSPTestConfig) *TestSuite {
	ctx, cancel := context.WithCancel(context.Background())
	return &TestSuite{
		Config:       config,
		Context:      ctx,
		Cancel:       cancel,
		initialized:  false,
		t:            t,
		LanguageName: config.Name,
	}
}

// Setup initializes the test suite, copies the workspace, and starts the LSP
func (ts *TestSuite) Setup() error {
	if ts.initialized {
		return fmt.Errorf("test suite already initialized")
	}

	// Create test output directory in the repo
	// Create a log file named after the test
	testName := ts.t.Name()
	// Clean the test name for use in a filename
	testName = strings.ReplaceAll(testName, "/", "_")
	testName = strings.ReplaceAll(testName, " ", "_")

	// Navigate to the repo root (assuming tests run from within the repo)
	// The executable is in a temporary directory, so find the repo root based on the package path
	pkgDir, err := filepath.Abs("../../../")
	if err != nil {
		return fmt.Errorf("failed to get absolute path to repo root: %w", err)
	}

	testOutputDir := filepath.Join(pkgDir, "test-output")
	if err := os.MkdirAll(testOutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create test-output directory: %w", err)
	}

	// Create a consistent directory for this language server
	// Extract the language name from the config
	langName := ts.Config.Name
	if langName == "" {
		langName = "unknown"
	}

	// Use a consistent directory name based on the language
	tempDir := filepath.Join(testOutputDir, langName, testName)
	logsDir := filepath.Join(tempDir, "logs")
	workspaceDir := filepath.Join(tempDir, "workspace")

	// Clean up previous test output
	if _, err := os.Stat(tempDir); err == nil {
		ts.t.Logf("Cleaning up previous test directory: %s", tempDir)
		if err := os.RemoveAll(workspaceDir); err != nil {
			ts.t.Logf("Warning: Failed to clean up previous test directory: %v", err)
		}
	}

	// Create a fresh directory
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("failed to create test directory: %w", err)
	}
	ts.TempDir = tempDir
	ts.t.Logf("Created test directory: %s", tempDir)

	// Set up logging
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	logFileName := fmt.Sprintf("%s.log", testName)
	ts.logFile = filepath.Join(logsDir, logFileName)

	// Clear file if it already existed
	if err := os.Remove(ts.logFile); err != nil {
		log.Printf("failed to remove old log file: %s", ts.logFile)
	}

	// Configure logging to write to the file
	if err := logging.SetupFileLogging(ts.logFile); err != nil {
		return fmt.Errorf("failed to set up logging: %w", err)
	}

	// Set log level based on environment variable or default to Info
	logLevel := logging.LevelInfo
	if envLevel := os.Getenv("LOG_LEVEL"); envLevel != "" {
		switch strings.ToUpper(envLevel) {
		case "DEBUG":
			logLevel = logging.LevelDebug
		case "INFO":
			logLevel = logging.LevelInfo
		case "WARN":
			logLevel = logging.LevelWarn
		case "ERROR":
			logLevel = logging.LevelError
		case "FATAL":
			logLevel = logging.LevelFatal
		}
	}
	logging.SetGlobalLevel(logLevel)

	ts.t.Logf("Logs will be written to: %s (log level: %s)", ts.logFile, logLevel.String())

	// Copy workspace template
	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		return fmt.Errorf("failed to create workspace directory: %w", err)
	}

	if err := CopyDir(ts.Config.WorkspaceDir, workspaceDir); err != nil {
		return fmt.Errorf("failed to copy workspace template: %w", err)
	}
	ts.WorkspaceDir = workspaceDir
	ts.t.Logf("Copied workspace from %s to %s", ts.Config.WorkspaceDir, workspaceDir)

	// Create and initialize LSP client
	client, err := lsp.NewClient(ts.Config.Command, ts.Config.Args...)
	if err != nil {
		return fmt.Errorf("failed to create LSP client: %w", err)
	}
	ts.Client = client
	ts.t.Logf("Started LSP: %s %v", ts.Config.Command, ts.Config.Args)

	// Initialize LSP and set up file watcher
	initResult, err := client.InitializeLSPClient(ts.Context, workspaceDir)
	if err != nil {
		return fmt.Errorf("initialize failed: %w", err)
	}
	ts.t.Logf("LSP initialized with capabilities: %+v", initResult.Capabilities)

	ts.Watcher = watcher.NewWorkspaceWatcher(client)
	go ts.Watcher.WatchWorkspace(ts.Context, workspaceDir)

	if err := client.WaitForServerReady(ts.Context); err != nil {
		return fmt.Errorf("server failed to become ready: %w", err)
	}

	// Give watcher time to set up and scan workspace
	initializeTime := 1000 // Default 1 second
	if ts.Config.InitializeTimeMs > 0 {
		initializeTime = ts.Config.InitializeTimeMs
	}
	ts.t.Logf("Waiting %d ms for LSP to initialize", initializeTime)
	time.Sleep(time.Duration(initializeTime) * time.Millisecond)

	ts.initialized = true
	return nil
}

// Cleanup stops the LSP and cleans up resources
func (ts *TestSuite) Cleanup() {
	ts.cleanupOnce.Do(func() {
		ts.t.Logf("Cleaning up test suite")

		// Cancel context to stop watchers
		ts.Cancel()

		// Shutdown LSP
		if ts.Client != nil {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			ts.t.Logf("Shutting down LSP client")
			err := ts.Client.Shutdown(shutdownCtx)
			if err != nil {
				ts.t.Logf("Shutdown failed: %v", err)
			}

			err = ts.Client.Exit(shutdownCtx)
			if err != nil {
				ts.t.Logf("Exit failed: %v", err)
			}

			err = ts.Client.Close()
			if err != nil {
				ts.t.Logf("Close failed: %v", err)
			}
		}

		// No need to close log files explicitly, logging package handles that

		ts.t.Logf("Test artifacts are in: %s", ts.TempDir)
		ts.t.Logf("Log file: %s", ts.logFile)
		ts.t.Logf("To clean up, run: rm -rf %s", ts.TempDir)
	})
}

// OpenFileAndWaitForDiagnostics opens a single absolute-path file and blocks until
// the language server publishes diagnostics for it (indicating the file has been
// processed), or the context expires. Returns true if diagnostics were received.
func (ts *TestSuite) OpenFileAndWaitForDiagnostics(ctx context.Context, absPath string) bool {
	uri := protocol.DocumentUri(lsp.FilePathToURI(absPath))
	ch := ts.Client.PrepareWaitForDiagnostics(uri)
	if err := ts.Client.OpenFile(ctx, absPath); err != nil {
		ts.t.Logf("OpenFile %s: %v", filepath.Base(absPath), err)
	}
	if err := ts.Client.NotifyChange(ctx, absPath); err != nil {
		ts.t.Logf("NotifyChange %s: %v", filepath.Base(absPath), err)
	}
	select {
	case <-ch:
		return true
	case <-ctx.Done():
		ts.t.Logf("Timed out waiting for diagnostics: %s", filepath.Base(absPath))
		return false
	}
}

// OpenFilesAndWaitForDiagnostics opens workspace-relative paths and blocks until
// the language server has published diagnostics for every file, or the context
// expires. All waiters are registered before any file is opened to avoid races.
func (ts *TestSuite) OpenFilesAndWaitForDiagnostics(ctx context.Context, relPaths []string) {
	type fileWaiterState struct {
		absPath    string
		ch         <-chan struct{}
		alreadySeen bool // diagnostics were already cached at waiter registration time
	}

	// Register waiters only for files the server has not yet published.
	// If publishDiagnostics already arrived during workspace init (before this
	// function was called), the file is considered indexed and we skip the wait.
	waiters := make([]fileWaiterState, 0, len(relPaths))
	for _, rel := range relPaths {
		absPath := filepath.Join(ts.WorkspaceDir, filepath.FromSlash(rel))
		uri := protocol.DocumentUri(lsp.FilePathToURI(absPath))
		_, alreadySeen := ts.Client.GetFileDiagnosticsCached(uri)
		var ch <-chan struct{}
		if !alreadySeen {
			ch = ts.Client.PrepareWaitForDiagnostics(uri)
		}
		waiters = append(waiters, fileWaiterState{absPath, ch, alreadySeen})
	}

	// Open all files.
	for _, w := range waiters {
		if err := ts.Client.OpenFile(ctx, w.absPath); err != nil {
			ts.t.Logf("OpenFile %s: %v", filepath.Base(w.absPath), err)
		}
	}

	// For files that weren't yet cached, nudge the server with didChange so the
	// waiter cannot be starved if didOpen alone doesn't produce a publish.
	for _, w := range waiters {
		if !w.alreadySeen {
			if err := ts.Client.NotifyChange(ctx, w.absPath); err != nil {
				ts.t.Logf("NotifyChange %s: %v", filepath.Base(w.absPath), err)
			}
		}
	}

	// Wait for each file to be processed.
	for _, w := range waiters {
		if w.alreadySeen {
			ts.t.Logf("Indexed (cached): %s", filepath.Base(w.absPath))
			continue
		}
		select {
		case <-w.ch:
			ts.t.Logf("Indexed: %s", filepath.Base(w.absPath))
		case <-ctx.Done():
			ts.t.Logf("Timed out waiting for diagnostics: %s", filepath.Base(w.absPath))
			return
		}
	}
}

// ReadFile reads a file from the workspace
func (ts *TestSuite) ReadFile(relPath string) (string, error) {
	path := filepath.Join(ts.WorkspaceDir, relPath)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return string(data), nil
}

// WriteFile writes content to a file in the workspace
func (ts *TestSuite) WriteFile(relPath, content string) error {
	path := filepath.Join(ts.WorkspaceDir, relPath)
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}

	// Give the watcher time to detect the file change
	time.Sleep(500 * time.Millisecond)
	return nil
}
