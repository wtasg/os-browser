package models

import "time"

type EntryType string

const (
	EntryTypeDirectory EntryType = "directory"
	EntryTypeFile      EntryType = "file"
	EntryTypeSymlink   EntryType = "symlink"
	EntryTypeSpecial   EntryType = "special"
)

type GitInfo struct {
	IsGitRepository  bool   `json:"is_git_repository"`
	RepositoryRoot   string `json:"repository_root,omitempty"`
	Branch           string `json:"branch,omitempty"`
	WorkingTreeClean bool   `json:"working_tree_clean"`
}

type FileInfo struct {
	Name          string     `json:"name"`
	Path          string     `json:"path"`
	AbsolutePath  string     `json:"absolute_path"`
	Type          EntryType  `json:"type"`
	Size          int64      `json:"size"`
	Modified      time.Time  `json:"modified"`
	Created       *time.Time `json:"created,omitempty"`
	SymlinkTarget string     `json:"symlink_target,omitempty"`
	ChildrenCount *int       `json:"children_count,omitempty"`
	Git           *GitInfo   `json:"git,omitempty"`
}

type DirectoryListing struct {
	Items      []FileInfo `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
	HasMore    bool       `json:"has_more"`
}

type ListOptions struct {
	PageSize int    `json:"page_size,omitempty"`
	Cursor   string `json:"cursor,omitempty"`
}

type SearchOptions struct {
	Query        string `json:"query"`
	Root         string `json:"root,omitempty"`
	MaxResults   int    `json:"max_results,omitempty"`
	MaxFileBytes int    `json:"max_file_bytes,omitempty"`
	TextSearch   bool   `json:"text_search,omitempty"`
}

type SearchResult struct {
	Path         string    `json:"path"`
	AbsolutePath string    `json:"absolute_path"`
	Name         string    `json:"name"`
	Type         EntryType `json:"type"`
	Size         int64     `json:"size"`
	Modified     time.Time `json:"modified"`
	Line         int       `json:"line,omitempty"`
	LineText     string    `json:"line_text,omitempty"`
}
