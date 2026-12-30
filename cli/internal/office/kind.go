package office

import (
	"path/filepath"
	"strings"
)

// Arten der Tätigkeit; nur sie gehen ans Büro.
const (
	KindWorking      = "working"
	KindReading      = "reading"
	KindDocumenting  = "documenting"
	KindFetchingTask = "fetching_task"
	KindWaiting      = "waiting"
	KindIdle         = "idle"
	// KindWaitingHelpers leitet das Büro ab; gesendet wird es nie.
	KindWaitingHelpers = "waiting_helpers"
)

// asks sind Werkzeuge, mit denen der Assistent auf den Menschen wartet.
func asks(tool string) bool {
	return tool == "AskUserQuestion" || tool == "ExitPlanMode" || tool == "request_user_input"
}

// KindFor leitet die Art aus dem Werkzeug ab. Der Dateiname wird nur hier auf
// dem Rechner angesehen und nie gesendet.
func KindFor(tool, file string) string {
	switch {
	case asks(tool):
		return KindWaiting
	case tool == "Skill" || tool == "WebFetch" || tool == "WebSearch" || tool == "web_search":
		return KindReading
	case tool == "Read":
		if isDoc(file) {
			return KindReading
		}
	case tool == "Edit" || tool == "Write" || tool == "MultiEdit" || tool == "NotebookEdit":
		if isDoc(file) {
			return KindDocumenting
		}
	case strings.HasPrefix(tool, "mcp__"):
		parts := strings.Split(strings.ToLower(tool), "__")
		op := parts[len(parts)-1]
		fetches := strings.HasPrefix(op, "get") || strings.HasPrefix(op, "list") || strings.HasPrefix(op, "search")
		name := strings.ToLower(tool)
		if fetches && (strings.Contains(name, "task") || strings.Contains(name, "work_item") || strings.Contains(name, "issue")) {
			return KindFetchingTask
		}
	}
	return KindWorking
}

func isDoc(file string) bool {
	if file == "" {
		return false
	}
	switch strings.ToLower(filepath.Ext(file)) {
	case ".md", ".mdx", ".rst", ".adoc":
		return true
	}
	return strings.Contains(filepath.ToSlash(file), "/docs/")
}
