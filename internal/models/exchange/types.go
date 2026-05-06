package exchange

const FolderMessageExchangeName = "file_sync_folder"
const StructureMessageExchangeName = "file_sync_structure"
const FileMessageExchangeName = "file_sync_file"

const FolderMessageQueueName = "folder_create"
const StructureMessageQueueName = "structure_create"
const FileMessageQueueName = "file_download"

const FolderSuccessExchangeName = "file_sync_folder_success"
const FolderFailureExchangeName = "file_sync_folder_failure"

const StructureSuccessExchangeName = "file_sync_structure_success"
const StructureFailureExchangeName = "file_sync_structure_failure"

const FileSuccessExchangeName = "file_sync_file_success"
const FileFailureExchangeName = "file_sync_file_failure"

type Severity int

const (
	REGULAR Severity = iota
	FATAL            = 1
)

type FolderMessage struct {
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	RealPath *string `json:"realPath,omitempty"`
}

type FolderStructureItem struct {
	Name       string                `json:"name"`
	Subfolders []FolderStructureItem `json:"subfolders"`
}

type StructureMessage struct {
	Type      string                `json:"type"`
	Name      string                `json:"name"`
	Path      string                `json:"path"`
	Structure []FolderStructureItem `json:"structure"`
}

type FileMessage struct {
	ID            string `json:"id"`
	VersionID     string `json:"vid"`
	ParentDir     string `json:"parent"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	ForceDownload bool   `json:"force"`
}

type FolderSuccessMessage struct {
	Type string `json:"type"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type FolderFailureMessage struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type StructureSuccessMessage struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type StructureFailureMessage struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type FileSuccessMessage struct {
	ID        string `json:"id"`
	VersionID string `json:"vid"`
	Name      string `json:"name"`
	Path      string `json:"path"`
}

type FileFailureMessage struct {
	ID        string   `json:"id"`
	VersionID string   `json:"vid"`
	Severity  Severity `json:"severity"`
}
