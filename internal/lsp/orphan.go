package lsp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	trackingDirName = "mcp-language-server"
	clangdName     = "clangd"
)

type trackingFile struct {
	ClangdPid int `json:"clangd_pid"`
}

func trackingDir() (string, error) {
	tmp := os.TempDir()
	dir := filepath.Join(tmp, trackingDirName)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("create tracking dir: %w", err)
	}
	return dir, nil
}

// WriteTrackingFile writes a tracking file so orphan cleanup can identify our clangd on future runs.
func WriteTrackingFile(mcpPid, clangdPid int) error {
	dir, err := trackingDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, fmt.Sprintf("%d.json", mcpPid))
	data, err := json.Marshal(trackingFile{ClangdPid: clangdPid})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// RemoveTrackingFile removes our tracking file on shutdown.
func RemoveTrackingFile(mcpPid int) error {
	dir, err := trackingDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, fmt.Sprintf("%d.json", mcpPid))
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// CleanupOrphans scans for stale tracking files (mcp process dead) and kills orphaned clangd processes.
func CleanupOrphans() {
	dir, err := trackingDir()
	if err != nil {
		lspLogger.Error("Orphan cleanup: %v", err)
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		lspLogger.Error("Orphan cleanup: read dir: %v", err)
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		mcpPidStr := strings.TrimSuffix(e.Name(), ".json")
		mcpPid, err := strconv.Atoi(mcpPidStr)
		if err != nil {
			continue
		}
		if isProcessAlive(mcpPid) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			_ = os.Remove(path)
			continue
		}
		var tf trackingFile
		if err := json.Unmarshal(data, &tf); err != nil {
			_ = os.Remove(path)
			continue
		}
		if tf.ClangdPid <= 0 {
			_ = os.Remove(path)
			continue
		}
		if !isProcessAliveAndNamed(tf.ClangdPid, clangdName) {
			_ = os.Remove(path)
			continue
		}
		if killProcess(tf.ClangdPid) {
			lspLogger.Info("Killed orphan clangd PID %d (parent %d was dead)", tf.ClangdPid, mcpPid)
		}
		_ = os.Remove(path)
	}
}
