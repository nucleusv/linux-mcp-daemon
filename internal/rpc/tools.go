package rpc

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"github.com/nucleusv/linux-mcp-daemon/internal/logging"
	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
	sudorules "github.com/nucleusv/linux-mcp-daemon/internal/tools/auth/sudo-rules"
	systemcontrol "github.com/nucleusv/linux-mcp-daemon/internal/tools/kernel/system-control"
	hostexec "github.com/nucleusv/linux-mcp-daemon/internal/tools/system/execute"

	"github.com/nucleusv/linux-mcp-daemon/internal/worker"
)

func (h *RPCHandler) HandleToolsList(session *Session, resp *JSONRPCResponse) {
	// One snapshot per request: a concurrent reload can't change the rules
	// between the authorization check and the call it authorizes.
	sudoCfg := h.Sudo()
	// Dynamically generate the tools list based on sudo rules.
	listDesc := "List the immediate entries in the absolute directory `path`. Like `ls -l`, it shows permissions, link counts, owners, sizes, modification times and symlink targets. Entry symlinks are listed without following them. Set `all` to true to include dotfiles, `.` and `..`. Set `long` to false to list only names in text output. JSON returns an array of entries, or `[]` for an empty listing. Results are uncapped. For recursive search use `files/find`. Root access requires a tool grant and a `paths` entry covering the directory."
	if sudoCfg.CanRunAsRoot(session.User, "files/list") {
		listDesc += " Your account has a root grant for this tool. Set `privileged` to true to use it."
	}

	dfDesc := "Report space on the filesystem that contains the absolute `path`, like `df` for one path. The result includes total bytes, used bytes, bytes available to non-root users and percent used. Used bytes exclude all free blocks, including reserved blocks. The percentage uses used bytes divided by used plus available bytes. Set `inodes` to true to see inode counts. Set `output_format` to `json` for a structured result. Use `disks/mounts` to find mount points or `disks/usage` to measure a directory tree. Root access requires a tool grant and a `paths` entry covering the path."
	if sudoCfg.CanRunAsRoot(session.User, "disks/free") {
		dfDesc += " Your account has a root grant for this tool. Set `privileged` to true to use it."
	}

	duDesc := "Measure the disk space used by the directory tree at the absolute `path`, like `du`. The default output is one total. Set `max_depth` to include directory totals or set `all` to true for a per-file list in text output. Counts allocated blocks by default. Set `apparent_size` to true for logical file sizes. Each hard-linked file counts once, and the walk avoids symlink targets. Patterns in `exclude` match full paths when they contain `/` and base names otherwise. Unreadable directories are skipped and can reduce the total. Root access requires a tool grant and a `paths` entry covering the path. Identical requests from the same user are cached for 60 seconds. JSON includes `total_size` and, with `max_depth` above 0, `directory_sizes` in bytes. Use `disks/free` for filesystem capacity."
	if sudoCfg.CanRunAsRoot(session.User, "disks/usage") {
		duDesc += " Your account has a root grant for this tool. Set `privileged` to true to use it."
	}

	filetypeDesc := "Identify the MIME type of the file at the absolute `path`, like `file -b --mime-type`. Uses the first 8 KiB of regular files and returns one plain-text line. A symlink is reported as `inode/symlink` without reading its target. Directories, devices, pipes and sockets also have `inode/` types. Use `files/read` for text contents or `files/list` for size and ownership. Root access requires a tool grant and a `paths` entry covering the path."
	if sudoCfg.CanRunAsRoot(session.User, "files/filetype") {
		filetypeDesc += " Your account has a root grant for this tool. Set `privileged` to true to use it."
	}

	pkgDesc := "List installed packages on Debian, Ubuntu or Alpine. Filter by exact `name` or a glob such as `openssh-*`. The `installed` view returns package names, versions and architectures. Set `view` to `upgradable` for installed and candidate versions from cached APT or APK repository indexes. The tool reports missing indexes as an error and includes cache age when available. It reads package metadata without refreshing indexes or installing updates. RPM is unsupported."
	if sudoCfg.CanRunAsRoot(session.User, "system/packages") {
		pkgDesc += " Your account has a root grant. With `worker.containerized` enabled, set `privileged` to true to query the host's package database."
	}

	mountsDesc := "List the filesystems mounted in the worker's mount namespace. Results are sorted by mount point and include the source device, filesystem type and mount options. Filter by exact `fs_type`, such as `ext4` or `tmpfs`. JSON returns an array of mounts, or `null` when no mount matches. Use `disks/free` for free space or `disks/list` for block devices."
	if sudoCfg.CanRunAsRoot(session.User, "disks/mounts") {
		mountsDesc += " Your account has a root grant. With `worker.containerized` enabled, set `privileged` to true to read the host's mount table."
	}

	usersDesc := "List local accounts from `/etc/passwd` and `/etc/group`, sorted by UID. Results include usernames, user and group IDs, home directories, shells and supplementary groups. The sources are local files, so results exclude directory accounts that exist only in LDAP or SSSD. Set `min_uid` to filter by minimum UID. For login history use `logs/logins`. For your account's root grants use `auth/sudo-rules`."
	if sudoCfg.CanRunAsRoot(session.User, "users/list") {
		usersDesc += " Your account has a root grant. With `worker.containerized` enabled, set `privileged` to true to read the host's account files."
	}

	loginsDesc := "Read login history with `last` or set `type` to `failed` for failed attempts from `lastb`. The selected command must be installed where the worker runs. Filter by `user` and use `limit` to return the most recent entries. Results are plain text and omit the log's trailing summary. Failed login records usually require root access. For account details use `users/list`. For authentication messages use `logs/journal-control`."
	if sudoCfg.CanRunAsRoot(session.User, "logs/logins") {
		loginsDesc += " Your account has a root grant. Set `privileged` to true to use it. With `worker.containerized` enabled, this reads the host's records."
	}

	toolsList := map[string]interface{}{
		"tools": []interface{}{
			map[string]interface{}{
				"name":          "system/execute",
				"tools_group":   "command",
				"linuxctl_verb": "execute",
				"description":   "Execute a command by its absolute path and arguments. The call uses the Linux account associated with the token by default. The absolute executable path and the ordered args array must match one complete argument sequence in mcp-sudo.yaml. Each argument matches a literal or a full-string regex. Built-in command restrictions still apply. Privileged execution requires a separate opt-in and only supports approved read-only commands. Returns exit_code, stdout, stderr and truncation and timeout flags. No shell is used.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"path":       map[string]interface{}{"type": "string", "description": "Absolute executable path from the caller's grant"},
					"args":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Arguments in exact order, without the executable. Use [] for no arguments."},
					"privileged": map[string]interface{}{"type": "boolean", "description": "Request root for a command that supports elevation. Defaults to false."},
				}, "required": []string{"path", "args"}},
			},
			map[string]interface{}{
				"name":          "files/list",
				"tools_group":   "files",
				"linuxctl_verb": "list",
				"description":   listDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format":  map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"path":           map[string]interface{}{"type": "string", "description": "Absolute path of the directory to list"},
						"all":            map[string]interface{}{"type": "boolean", "description": "Include dotfiles, . and .. (ls -a)"},
						"long":           map[string]interface{}{"type": "boolean", "description": "Long listing like ls -l: type+permissions, links, owner, group, size, date, symlink target. Default true; false lists names only"},
						"human_readable": map[string]interface{}{"type": "boolean", "description": "Sizes like 4.0K, 1.5M (ls -h); default is bytes"},
						"sort":           map[string]interface{}{"type": "string", "enum": []string{"name", "size", "time"}, "description": "Sort by name (default), size (largest first) or time (newest first)"},
						"reverse":        map[string]interface{}{"type": "boolean", "description": "Reverse the sort order (ls -r)"},
						"dirs_first":     map[string]interface{}{"type": "boolean", "description": "List directories before files"},
						"numeric_ids":    map[string]interface{}{"type": "boolean", "description": "Show numeric uid/gid instead of names (ls -n)"},
						"privileged":     map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "files/compress",
				"tools_group":   "files",
				"linuxctl_verb": "compressed",
				"description":   "Compress a regular file with gzip. Give absolute source and destination paths. The tool preserves the source and refuses an existing destination. Input is limited to 256 MiB. Returns JSON with the destination and byte counts. To decompress, use files/decompress. The legacy operation parameter still accepts gzip or gunzip.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"source":      map[string]interface{}{"type": "string", "description": "Absolute path to the input file"},
					"destination": map[string]interface{}{"type": "string", "description": "Absolute path to the new output file"},
					"operation":   map[string]interface{}{"type": "string", "enum": []string{"gzip", "gunzip"}, "description": "Legacy option. Defaults to gzip. Use files/decompress for new decompression calls."},
					"privileged":  map[string]interface{}{"type": "boolean", "description": "Run as root with a files/compress grant covering both paths."},
				}, "required": []string{"source", "destination"}},
			},
			map[string]interface{}{
				"name":          "files/decompress",
				"tools_group":   "files",
				"linuxctl_verb": "decompress",
				"description":   "Decompress a gzip file into a new file. Give absolute source and destination paths. The tool preserves the source and refuses an existing destination. Input and output are each limited to 256 MiB. Returns JSON with the destination and byte counts. Use files/archive-extract to extract files from a tar.gz archive.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"source":      map[string]interface{}{"type": "string", "description": "Absolute path to the gzip file"},
					"destination": map[string]interface{}{"type": "string", "description": "Absolute path to the new output file"},
					"privileged":  map[string]interface{}{"type": "boolean", "description": "Run as root with a files/decompress grant covering both paths"},
				}, "required": []string{"source", "destination"}},
			},
			map[string]interface{}{
				"name":          "files/archive-extract",
				"tools_group":   "files",
				"linuxctl_verb": "extracted",
				"description":   "Extract regular files and directories from a tar or gzip-compressed tar archive. Provide absolute archive path and a new absolute destination directory. The tool detects gzip automatically. To require gzip, set compression to gz. The optional format is tar. The archive may contain up to 10,000 entries, with a 256 MiB scan limit before and after decompression. Links, unsafe paths, special files and existing destinations are refused. Returns JSON with the destination, entry count and bytes written.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"path":        map[string]interface{}{"type": "string", "description": "Absolute archive path"},
					"destination": map[string]interface{}{"type": "string", "description": "Absolute path to the new extraction directory"},
					"format":      map[string]interface{}{"type": "string", "const": "tar", "description": "Archive format. Use tar when specifying the format."},
					"compression": map[string]interface{}{"type": "string", "const": "gz", "description": "Require gzip compression. Omit to detect compression from the archive."},
					"privileged":  map[string]interface{}{"type": "boolean", "description": "Run as root with a files/archive-extract grant covering both paths."},
				}, "required": []string{"path", "destination"}},
			},
			map[string]interface{}{
				"name":          "files/archive-create",
				"tools_group":   "files",
				"linuxctl_verb": "archive",
				"description":   "Write the directory at the absolute `source` path to a new `tar` or `tar.gz` archive at the absolute `destination` path. Member names are relative, and symlinks are stored as links. The limit is 10,000 entries and 256 MiB of source file content. An existing destination is refused. Returns JSON with the destination, entry count and bytes written.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"source":      map[string]interface{}{"type": "string", "description": "Absolute path to the source directory"},
					"destination": map[string]interface{}{"type": "string", "description": "Absolute path to the new archive"},
					"format":      map[string]interface{}{"type": "string", "enum": []string{"tar", "tar.gz"}, "description": "Use tar for plain tar. The legacy tar.gz value also selects gzip compression."},
					"compression": map[string]interface{}{"type": "string", "enum": []string{"gz"}, "description": "Set to gz for gzip compression. Omit for plain tar with format tar."},
					"privileged":  map[string]interface{}{"type": "boolean", "description": "Run as root with a files/archive-create grant covering both paths."},
				}, "required": []string{"source", "destination", "format"}},
			},
			map[string]interface{}{
				"name":          "files/archive-read",
				"tools_group":   "files",
				"linuxctl_verb": "archive-read",
				"description":   "Inspect a tar or gzip-compressed tar archive at the absolute `path` without extracting it. Omit `member` to list entries as JSON, or pass the exact `member` name to read a regular UTF-8 text file. Use `contains` to return lines containing literal text from that member. The scan checks up to 1,000 entries and 128 MiB of archive data before and after decompression. Member text is capped at 256 KiB. Check `scan_limit` for an incomplete listing or `truncated` for shortened member text.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"path":       map[string]interface{}{"type": "string", "description": "Absolute archive path"},
					"member":     map[string]interface{}{"type": "string", "description": "Exact entry name from the archive listing"},
					"contains":   map[string]interface{}{"type": "string", "description": "Keep lines of the selected member containing this literal text"},
					"regex":      map[string]interface{}{"type": "string", "description": textmatch.RegexDescription + " Requires member."},
					"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root with a files/archive-read grant covering the archive path."},
				}, "required": []string{"path"}},
			},
			map[string]interface{}{
				"name":          "files/read",
				"tools_group":   "files",
				"linuxctl_verb": "get",
				"description":   "Read text from the absolute file `path`. The default returns up to 10 KiB of plain text and adds a warning when it reaches that limit. Select a 1-based inclusive line range or a byte range. The plain-text line range takes precedence over bytes and has a 64 KiB line limit. Use `contains` for literal matching, `tail_lines` for the last scanned lines, or `compression` set to `gzip` for compressed logs. These options use bounded line search and return JSON with line numbers, scan status and omitted match count. Line search uses up to 8 MiB of expanded input and retains up to 1 MiB of matched text. It rejects byte ranges. Root access requires a tool grant and a `paths` entry covering the file.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"compression": map[string]interface{}{"type": "string", "enum": []string{"plain", "gzip"}, "description": "Use bounded line search with plain text or gzip-compressed input"},
						"contains":    map[string]interface{}{"type": "string", "description": "Literal text to match within each line"},
						"regex":       map[string]interface{}{"type": "string", "description": textmatch.RegexDescription},
						"ignore_case": map[string]interface{}{"type": "boolean", "description": "Match the literal text in contains without regard to case"},
						"max_matches": map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 1000, "description": "Return the last matching lines, default 100"},
						"tail_lines":  map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 1000, "description": "Return the last lines in the scanned range. Omit contains and max_matches when using this option."},

						"path":       map[string]interface{}{"type": "string", "description": "Absolute path of the file to read"},
						"start_line": map[string]interface{}{"type": "integer", "description": "First line to return (1-indexed). With or without end_line it takes precedence over offset/limit; alone it reads to the end of the file"},
						"end_line":   map[string]interface{}{"type": "integer", "description": "Last line to return, inclusive. If only end_line is given, the range starts at line 1. In line search mode, end_line below start_line is an error."},
						"offset":     map[string]interface{}{"type": "integer", "description": "Byte offset to start at; ignored when start_line/end_line is given. Without limit at most 10240 bytes are returned"},
						"limit":      map[string]interface{}{"type": "integer", "description": "Number of bytes to return (no upper cap). With no selection at all, the first 10240 bytes are returned"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "files/create",
				"tools_group":   "files",
				"linuxctl_verb": "create",
				"description":   "Create or overwrite a file at the absolute `path`. Nonempty `content` replaces all existing contents and is written as supplied. If `content` is empty or omitted, the tool creates an empty file or updates an existing file's timestamps while preserving its contents. Missing parent directories are created. Writes are non-atomic. Root access requires a tool grant and a `paths` entry covering the file. A restricted root grant rejects symlinks in the path. The reply is one line of text. Use `files/update` to append or replace lines.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path":       map[string]interface{}{"type": "string", "description": "Absolute path of the file; missing parent directories are created"},
						"content":    map[string]interface{}{"type": "string", "description": "Text to write; replaces any existing content entirely, no newline is added. Omit or leave empty to only create an empty file or refresh its mtime (never truncates)"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "files/update",
				"tools_group":   "files",
				"linuxctl_verb": "update",
				"description":   "Edit the file at the absolute `path` in place. Set `truncate` to true by itself to empty an existing regular file. Set `append` to true to add `content` exactly as supplied or create a missing file when its parent exists. Otherwise give both `start_line` and `end_line` to replace an inclusive 1-based range. An `end_line` beyond the file stops at the last line. A `start_line` beyond the file adds a new last line. Empty replacement text leaves a blank line. Changes are non-atomic and preserve the mode and owner of existing files. The reply is a text confirmation. Root access requires a tool grant and a `paths` entry covering the file. Use `files/read` to inspect the range first.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"truncate":   map[string]interface{}{"type": "boolean", "description": "Empty an existing regular file in place without reading it. Omit content and line arguments."},
						"path":       map[string]interface{}{"type": "string", "description": "Absolute path of the file to edit"},
						"content":    map[string]interface{}{"type": "string", "description": "Text to append, or to replace the line range with (no newline is added when appending)"},
						"append":     map[string]interface{}{"type": "boolean", "description": "If true, append content at the end (creates the file if missing); takes precedence over start_line/end_line"},
						"start_line": map[string]interface{}{"type": "integer", "description": "First line to replace, numbered from 1. Give both start_line and end_line for line replacement."},
						"end_line":   map[string]interface{}{"type": "integer", "description": "Last line to replace (inclusive, >= start_line; past the end of the file is clamped)"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "files/deleted-open",
				"tools_group":   "files",
				"linuxctl_verb": "deleted-open",
				"description":   "Find deleted files that visible processes still hold open on the filesystem containing the absolute `mount` path. Use this to investigate space that stays allocated after a file is deleted. JSON lists the former path, PID, file descriptor, device, inode and size in bytes. `partial` means some descriptors could not be inspected. `truncated` means there are more matches than the requested limit. Root scans require a tool grant and a `paths` entry covering `/`.",
				"inputSchema": map[string]interface{}{"type": "object", "required": []string{"mount"}, "properties": map[string]interface{}{
					"mount":      map[string]interface{}{"type": "string", "description": "Absolute path on the filesystem to inspect"},
					"limit":      map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 1000, "default": 50, "description": "Maximum matching file descriptors to return, from 1 to 1000. The default is 50."},
					"privileged": map[string]interface{}{"type": "boolean", "description": "Read other users' descriptors with an unrestricted filesystem grant"},
				}},
			},
			map[string]interface{}{
				"name":        "lvm/pvs",
				"tools_group": "lvm", "linuxctl_verb": "pvs",
				"description": "List the LVM physical volumes visible to the worker. JSON includes the backing device, physical volume UUID, volume group name and size in bytes. Requires LVM2. " + h.lvmAvailability("pvs"),
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"privileged": map[string]interface{}{"type": "boolean", "description": "Inspect host devices with the matching grant"}}},
			},
			map[string]interface{}{
				"name":        "lvm/vgs",
				"tools_group": "lvm", "linuxctl_verb": "vgs",
				"description": "List the LVM volume groups visible to the worker. JSON includes group names, UUIDs, capacity and free bytes. Requires LVM2. " + h.lvmAvailability("vgs"),
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"privileged": map[string]interface{}{"type": "boolean", "description": "Inspect host devices with the matching grant"}}},
			},
			map[string]interface{}{
				"name":        "lvm/lvs",
				"tools_group": "lvm", "linuxctl_verb": "lvs",
				"description": "List the LVM logical volumes visible to the worker. JSON includes volume names, UUIDs, volume groups, sizes in bytes, attributes and backing devices. Requires LVM2. " + h.lvmAvailability("lvs"),
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"privileged": map[string]interface{}{"type": "boolean", "description": "Inspect host devices with the matching grant"}}},
			},
			map[string]interface{}{
				"name":          "files/find",
				"tools_group":   "files",
				"linuxctl_verb": "find",
				"description":   "Search the directory tree at `path` for entries matching all supplied filters. Filter by base name glob, file type, time since modification or size. The default path is `/`. A search from `/` skips `/proc`, `/sys`, `/dev` and `/run`. Unreadable directories are skipped, and symlinks are returned as entries without traversal. Results are uncapped, so use a narrower `path`, filters or `max_depth` for a large tree. Returns paths in sorted order. JSON includes `path`, `size` in bytes and `type`. Root access requires a tool grant and a `paths` entry covering the search path. Use `files/list` to list one directory.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"human_readable": map[string]interface{}{"type": "boolean", "description": "Text output only: sizes like 1.5 KiB; default is bytes"},
						"output_format":  map[string]interface{}{"type": "string", "description": "json (yaml, table and wide return the same JSON) gives an array of objects with path, size, type; default is text"},
						"path":           map[string]interface{}{"type": "string", "description": "Absolute starting directory (default /). A large tree with no filter can take longer than the 30 s worker limit"},
						"name":           map[string]interface{}{"type": "string", "description": "Glob on the file's base name only, case-sensitive, e.g. '*.log' (not a path pattern)"},
						"type":           map[string]interface{}{"type": "string", "description": "f file, d directory, l symlink, b, c, p, s; or a comma list such as 'f,d'"},
						"mtime":          map[string]interface{}{"type": "string", "description": "Days since modification: '+7' older than 7 days, '-1' within the last day, '7' exactly 7 days"},
						"size":           map[string]interface{}{"type": "string", "description": "'+100M' larger than 100 MiB, '-10k' smaller than 10 KiB; units b c w k M G, rounded up to the unit"},
						"max_depth":      map[string]interface{}{"type": "integer", "description": "Levels below path to descend (1 = direct children); omit or 0 for unlimited"},
						"privileged":     map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{},
				},
			},
			map[string]interface{}{
				"name":          "files/filetype",
				"tools_group":   "files",
				"linuxctl_verb": "filetype",
				"description":   filetypeDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path":       map[string]interface{}{"type": "string", "description": "Absolute path to the file"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "files/chmod",
				"tools_group":   "files",
				"linuxctl_verb": "chmod",
				"description":   "Change permissions on the file or directory at the absolute `path`. Give an octal or symbolic `mode`. On directories, ordinary numeric modes preserve setuid and setgid bits. Use an explicit five-digit mode such as `00755` to clear them. Paths containing symlinks are refused. With `recursive` set to true, the tool skips symlinks, reports skips and per-entry errors, and can make partial changes. A single change reports the old and new mode or `unchanged`. Root access requires a tool grant and a `paths` entry covering the path. Use `files/chown` to change ownership and `files/list` to check the result.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path":       map[string]interface{}{"type": "string", "description": "Absolute path"},
						"mode":       map[string]interface{}{"type": "string", "description": "Octal (644, 0755, 4755) or symbolic (u+x, go-w, a=r, +X, u+s, +t; comma-separated)"},
						"recursive":  map[string]interface{}{"type": "boolean", "description": "Also apply to everything below a directory (symlinks are skipped, never followed)"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root - needed for files you don't own. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path"},
					},
					"required": []string{"path", "mode"},
				},
			},
			map[string]interface{}{
				"name":          "files/chown",
				"tools_group":   "files",
				"linuxctl_verb": "chown",
				"description":   "Change the owner, group or both for the file or directory at the absolute `path`. The `owner` argument accepts `user`, `user:group`, `:group` or `user:` for the user's login group. Use names from the worker's local account files or numeric IDs. Changing the owner normally requires root. Root access requires a tool grant and a `paths` entry covering the path. Paths containing symlinks are refused. Recursive calls skip symlinks, report per-entry errors and can make partial changes. A single change reports the old and new owner and group, or `unchanged`. Use `files/chmod` to change permissions.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path":       map[string]interface{}{"type": "string", "description": "Absolute path"},
						"owner":      map[string]interface{}{"type": "string", "description": "user, user:group, :group, or user: (the user's login group); names or numeric ids"},
						"recursive":  map[string]interface{}{"type": "boolean", "description": "Also apply to everything below a directory (symlinks are skipped, never followed)"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root - required to change ownership. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path"},
					},
					"required": []string{"path", "owner"},
				},
			},
			map[string]interface{}{
				"name":          "disks/free",
				"tools_group":   "disks",
				"linuxctl_verb": "free",
				"description":   dfDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format":  map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"path":           map[string]interface{}{"type": "string", "description": "Absolute path to check"},
						"inodes":         map[string]interface{}{"type": "boolean", "description": "Report inode counts instead of block usage (-i); supports JSON counts and percent"},
						"human_readable": map[string]interface{}{"type": "boolean", "description": "Sizes like 53.2 GiB (df -h); default is bytes"},
						"privileged":     map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "disks/usage",
				"tools_group":   "disks",
				"linuxctl_verb": "usage",
				"description":   duDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"human_readable":  map[string]interface{}{"type": "boolean", "description": "Sizes like du -h (4.0 KiB); default is bytes"},
						"output_format":   map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"path":            map[string]interface{}{"type": "string", "description": "Absolute path of the directory to measure"},
						"max_depth":       map[string]interface{}{"type": "integer", "description": "0 or omitted: grand total only; N: also list directories up to N levels deep, largest first"},
						"one_file_system": map[string]interface{}{"type": "boolean", "description": "Skip directories on different file systems (-x)"},
						"exclude":         map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Patterns to skip: one containing '/' matches the full path (e.g. '/proc', '/var/lib/*'), others the base name (e.g. '*.tmp')"},
						"all":             map[string]interface{}{"type": "boolean", "description": "Also list every file, largest first (text output only)"},
						"apparent_size":   map[string]interface{}{"type": "boolean", "description": "Report logical file sizes instead of allocated disk blocks"},
						"threshold":       map[string]interface{}{"type": "integer", "description": "Bytes: a positive value hides entries smaller than this, a negative value hides larger ones (printed lines only)"},
						"separate_dirs":   map[string]interface{}{"type": "boolean", "description": "For directories do not include size of subdirectories (-S)"},
						"privileged":      map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused"},
					},
					"required": []string{"path"},
				},
			},
			map[string]interface{}{
				"name":          "processes/top",
				"tools_group":   "processes",
				"linuxctl_verb": "top",
				"description":   "Take a snapshot of system load, CPU, memory, swap and process activity from `/proc`, like `top`. Measures CPU use over `interval_ms`, one second by default and up to ten seconds. Results are sorted by CPU use by default. Use `sort_by`, `user` and `limit` to focus the process list. `wide` output includes parent PIDs, thread counts and full command lines, which can contain secrets. JSON and YAML return `summary` and `processes`, with memory in bytes. Use `processes/list` to find a PID or `network/connections` to find the process that owns a socket.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"human_readable": map[string]interface{}{"type": "boolean", "description": "Memory like top (MiB header, m/g columns); default is bytes"},
						"sort_by":        map[string]interface{}{"type": "string", "enum": []string{"cpu", "mem", "res", "time", "pid"}, "description": "Sort column: cpu (default, like top), mem/res (resident memory), time (total CPU time), pid"},
						"limit":          map[string]interface{}{"type": "integer", "description": "Maximum processes to list (default: all)"},
						"user":           map[string]interface{}{"type": "string", "description": "Only this user's processes"},
						"interval_ms":    map[string]interface{}{"type": "integer", "description": "%CPU sampling interval in milliseconds (default 1000, max 10000)"},
						"output_format":  map[string]interface{}{"type": "string", "description": "Default/table: top's own layout. wide: adds PPID, THR and full command lines (like top -c). json/yaml: structured {summary, processes}, memory in bytes (mem_bytes, swap_bytes, virt_bytes, res_bytes, shr_bytes)"},
						"privileged":     map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
				},
			},
			map[string]interface{}{
				"name":          "processes/list",
				"tools_group":   "processes",
				"linuxctl_verb": "get",
				"description":   "List processes visible in `/proc`, including PID, parent PID, user, state, resident memory and command line. Filter by exact `user` or `pid`. Sort by PID by default, or set `sort_by` to `mem` or `cpu`. The `cpu` sort samples for half a second and adds CPU percent. `limit` applies after sorting. JSON reports resident memory as `rss_bytes`. Command lines can contain secrets. For system-wide CPU and memory totals use `processes/top`. For details on one process use the `process://<pid>/<target>` resource.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"human_readable": map[string]interface{}{"type": "boolean", "description": "RSS like 10Mi; default is bytes"},
						"output_format":  map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"user":           map[string]interface{}{"type": "string", "description": "Exact username"},
						"pid":            map[string]interface{}{"type": "integer", "description": "Filter to a single specific PID"},
						"sort_by":        map[string]interface{}{"type": "string", "description": "pid (default), mem (RSS, largest first) or cpu (samples for 0.5 s)"},
						"limit":          map[string]interface{}{"type": "integer", "description": "Maximum rows returned, applied after sorting"},
						"privileged":     map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
				},
			},
			map[string]interface{}{
				"name":          "processes/delete",
				"tools_group":   "processes",
				"linuxctl_verb": "delete",
				"description":   "Send one signal to the process identified by a positive `pid`. The default `SIGTERM` asks it to exit. `SIGSTOP` pauses it and `SIGCONT` resumes it. Use a signal name, with or without the `SIG` prefix. PID 1 and the daemon's own processes are refused. Sending a signal to another user's process may require a root grant and `privileged` set to true. The text reply confirms the signal was sent. Use `processes/list` to confirm the process identity or check whether it has exited. Use `services/manage` or `docker/manage` to stop a managed service or container.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Ignored - the reply is always text"},
						"pid":           map[string]interface{}{"type": "integer", "description": "PID to signal (positive integer; PID 1 and mcpd itself are refused)"},
						"signal":        map[string]interface{}{"type": "string", "description": "SIGTERM (default), SIGKILL, SIGHUP, SIGINT, SIGQUIT, SIGUSR1, SIGUSR2, SIGSTOP, SIGCONT or SIGABRT; SIG prefix optional, case-insensitive"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root to signal other users' processes. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
					"required": []string{"pid"},
				},
			},
			map[string]interface{}{
				"name":          "network/nslookup",
				"tools_group":   "network",
				"linuxctl_verb": "nslookup",
				"description":   "Resolve a hostname using the worker's configured resolver. It may send DNS queries or use local resolver data. Set `record_type` to `A`, `AAAA`, `CNAME`, `TXT`, `MX` or `NS`. The default `ANY` runs these lookups separately. The `timeout` covers all lookups and defaults to five seconds. Returns JSON with `host` and `records` as type and value pairs. An empty array means no matching records for a resolvable name. An unresolvable name returns an error. For TCP reachability use `network/tcp-connect`.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"timeout":     map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 20, "default": 5, "description": "Deadline for the entire DNS query in seconds"},
						"host":        map[string]interface{}{"type": "string", "description": "Hostname to resolve, e.g. example.com (an IP address is not reverse-resolved)"},
						"record_type": map[string]interface{}{"type": "string", "description": "A, AAAA, CNAME, TXT, MX, NS or ANY (default ANY: all of these are looked up in turn)"},
					},
					"required": []string{"host"},
				},
			},
			map[string]interface{}{
				"name":          "network/curl",
				"tools_group":   "network",
				"linuxctl_verb": "curl",
				"description":   "Send an HTTP or HTTPS request to `url` and follow redirects. The default method is `GET`. Methods such as `POST`, `PUT` and `DELETE` can change the remote system. Returns JSON with the final status code, headers and response body. Check `status_code` for HTTP errors. The timeout defaults to ten seconds, subject to the worker timeout. `max_body` defaults to 1 MiB and is capped at 10 MiB. `truncated` is true when the body is shortened. Set `timings` to true for DNS, TCP, TLS, first-byte and total times in milliseconds for each hop. An unmeasured phase is `null`, for example when a connection is reused. A caller's `network` policy checks each destination, including redirects, and disables environment proxies. Without a policy, the worker uses proxy settings from its environment. Set `insecure` to true to skip certificate verification.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"url":      map[string]interface{}{"type": "string", "description": "Full URL including scheme, e.g. https://example.com/api"},
						"method":   map[string]interface{}{"type": "string", "description": "HTTP method, converted to uppercase. Defaults to GET."},
						"body":     map[string]interface{}{"type": "string", "description": "Request body"},
						"headers":  map[string]interface{}{"type": "object", "description": "Request headers, e.g. {\"Content-Type\": \"application/json\"}", "additionalProperties": map[string]interface{}{"type": "string"}},
						"insecure": map[string]interface{}{"type": "boolean", "description": "Skip TLS certificate verification"},
						"timeout":  map[string]interface{}{"type": "number", "description": "Whole seconds for the request and response. Defaults to 10, subject to the worker timeout."},
						"max_body": map[string]interface{}{"type": "integer", "description": "Return at most this many bytes of the response body (default 1048576 = 1 MiB, max 10 MiB); a cut body has truncated: true"},
						"timings":  map[string]interface{}{"type": "boolean", "description": "Report DNS, TCP, TLS, first-byte and total time in milliseconds for each request and redirect"},
					},
					"required": []string{"url"},
				},
			},
			map[string]interface{}{
				"name":          "network/arp",
				"tools_group":   "network",
				"linuxctl_verb": "arp",
				"description":   "Read the IPv4 ARP cache in the worker's network namespace to see known IP-to-MAC mappings. Set `interface` to an exact name such as `eth0` to filter the cache. The tool sends no probes. Returns a JSON array with `ip_address`, `hw_type`, `flags`, `hw_address`, `mask` and `device`, or `null` when no entries match. Use `network/connections` for sockets and `network/icmp-ping` for ICMP reachability.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"interface": map[string]interface{}{"type": "string", "description": "Exact interface name such as eth0; omit for all interfaces"},
					},
				},
			},
			map[string]interface{}{
				"name":          "network/ping",
				"tools_group":   "network",
				"linuxctl_verb": "ping",
				"description":   "Test whether a TCP port accepts one connection, then close it. The default port is 80 and the default timeout is 5 seconds. The call follows the caller's network policy. Returns JSON with `host`, `port`, `success`, `latency_ms` including DNS, and `error` on failure. This legacy tool checks TCP reachability. For an explicit port check with a status code use `network/tcp-connect`. For ICMP echo requests use `network/icmp-ping`.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"host":    map[string]interface{}{"type": "string", "description": "Hostname or IP address to connect to"},
						"port":    map[string]interface{}{"type": "number", "description": "TCP port, whole number (default 80)"},
						"timeout": map[string]interface{}{"type": "number", "description": "Seconds, whole number (default 5)"},
					},
					"required": []string{"host"},
				},
			},
			map[string]interface{}{
				"name":          "network/icmp-ping",
				"tools_group":   "network",
				"linuxctl_verb": "icmp-ping",
				"description":   "Send ICMP echo requests to one address allowed by the caller's network policy. The default is 3 requests with a 5-second ping deadline. Requires the Linux `ping` command and permission to send echo requests. Returns JSON with `host`, `address`, `success` and `output` from ping, including packet loss. Read `success` to tell whether a reply arrived. Use `network/tcp-connect` to test a port.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"host":    map[string]interface{}{"type": "string", "description": "Hostname or IP address to ping"},
						"count":   map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 5, "description": "Number of echo requests (default 3)"},
						"timeout": map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 20, "description": "Ping deadline in seconds (default 5)"},
					},
					"required": []string{"host"},
				},
			},
			map[string]interface{}{
				"name":          "network/certificate",
				"tools_group":   "network",
				"linuxctl_verb": "certificate",
				"description":   "Check the TLS leaf certificate served by a hostname or IP address. The default port is 443 and the default timeout is 5 seconds for DNS, TCP and TLS. Returns JSON with the subject, issuer, alternative names, validity dates and certificate verification result. An untrusted, expired or mismatched certificate can still be reported with verification failure. The call follows the caller's network policy and sends no application data.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"host":    map[string]interface{}{"type": "string", "description": "DNS hostname or IP address"},
					"port":    map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 65535, "description": "TLS port, default 443"},
					"timeout": map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 20, "description": "Deadline in seconds for DNS, TCP and TLS, default 5"},
				}, "required": []string{"host"}},
			},
			map[string]interface{}{
				"name":          "network/tcp-connect",
				"tools_group":   "network",
				"linuxctl_verb": "tcp-connect",
				"description":   "Open and close one TCP connection from the worker to a hostname or IP address and a required port. The default timeout is 5 seconds and the call follows the caller's network policy. Returns JSON with `host`, `port`, `success`, `latency_ms` including DNS, `status` (`connected`, `refused`, `timeout` or `error`), and `error` on failure. Use `network/curl` for an HTTP response or `network/connections` for local sockets.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"host":    map[string]interface{}{"type": "string", "description": "Hostname or IP address to connect to"},
						"port":    map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 65535, "description": "TCP port to connect to"},
						"timeout": map[string]interface{}{"type": "integer", "description": "Seconds to wait (default 5), subject to the worker timeout"},
					},
					"required": []string{"host", "port"},
				},
			},
			map[string]interface{}{
				"name":          "network/connections",
				"tools_group":   "network",
				"linuxctl_verb": "connections",
				"description":   "List TCP and UDP sockets in the worker's network namespace, with addresses, ports, queue sizes and visible owning processes. Filter by local or peer `port`, owning `pid`, or `state`. `LISTEN` includes unconnected UDP sockets. State names are case-insensitive and support groups such as `connected` and `synchronized`. Process and file descriptor details require access to `/proc/PID/fd`. A grant for `privileged: true` can expose other users' processes. The default is text similar to `ss -tuanp`. Set `output_format` to `json` for an array, or `[]` when nothing matches.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"pid":           map[string]interface{}{"type": "integer", "minimum": 1, "description": "Only sockets with this visible owning PID"},
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"state":         map[string]interface{}{"type": "string", "description": "Filter by TCP state, case-insensitive (LISTEN/listening, ESTABLISHED, TIME_WAIT, CLOSE_WAIT, SYN_SENT, ...). Omit to list all sockets - active connections and listening ports."},
						"port":          map[string]interface{}{"type": "integer", "description": "Match sockets whose local or peer port equals this"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root to see PIDs of other users. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
				},
			},
			map[string]interface{}{
				"name":          "memory/usage",
				"tools_group":   "memory",
				"linuxctl_verb": "usage",
				"description":   "Read memory and swap usage from `/proc/meminfo`. Used memory is total minus available memory. If `MemAvailable` is missing or invalid, available memory is estimated from free memory, buffers, cache and reclaimable slab, up to the total. Text output uses bytes by default. Set `human_readable` for sizes such as `1.8Gi` or `detailed` for the raw file. JSON output always gives summary fields in bytes. Use `processes/top` or `processes/list` for per-process usage.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"human_readable": map[string]interface{}{"type": "boolean", "description": "Sizes like free -h (1.8Gi); default is bytes"},
						"output_format":  map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"detailed":       map[string]interface{}{"type": "boolean", "description": "Return the raw /proc/meminfo instead of the summary (text output only; ignored with output_format json)"},
					},
				},
			},
			map[string]interface{}{
				"name":          "services/manage",
				"tools_group":   "system",
				"linuxctl_verb": "services",
				"description":   "Start, stop, restart, reload, enable or disable one systemd service over D-Bus. The `.service` suffix is added when omitted. Start, stop, restart and reload wait for the systemd job and report its status in text. Check the status for `done` before treating the action as successful. Reload requires a unit that supports it. Enable and disable change startup configuration without starting or stopping the service. A root grant in `mcp-sudo.yaml` is usually required. Use `services/list` or `service://<name>/status` to check state and `logs/journal-control` for logs.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"service":    map[string]interface{}{"type": "string", "description": "Unit name; '.service' is appended if missing (e.g. 'kubelet' or 'kubelet.service')"},
						"action":     map[string]interface{}{"type": "string", "enum": []string{"start", "stop", "restart", "reload", "enable", "disable"}, "description": "start, stop, restart and reload wait for the systemd job; enable and disable only change start at boot"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root. Normally required (polkit); needs a grant for this tool in mcp-sudo.yaml"},
					},
					"required": []string{"service", "action"},
				},
			},
			map[string]interface{}{
				"name":          "services/list",
				"tools_group":   "system",
				"linuxctl_verb": "services",
				"description":   "List `.service` units currently loaded by systemd, with description and load, active and substate. An installed unit can be absent if systemd has never loaded it. A name pattern supports `*` at the start or end, or both. Include `.service` for an exact name. State filters match exactly. The default is text. Set `output_format` to `json` for an array, or `[]` when nothing matches. Use `service://<name>/status` for one unit and `services/manage` to change it.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"pattern":       map[string]interface{}{"type": "string", "description": "Only a leading and/or trailing * is supported ('kube*', '*ssh*'); without * an exact unit name including '.service'"},
						"active_state":  map[string]interface{}{"type": "string", "description": "Exact state: 'active', 'failed' or 'inactive'"},
						"load_state":    map[string]interface{}{"type": "string", "description": "Exact state: 'loaded' or 'not-found'"},
						"sub_state":     map[string]interface{}{"type": "string", "description": "Exact state: 'running', 'exited' or 'dead'"},
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root (may be required depending on policies)"},
					},
					"required": []string{},
				},
			},
			map[string]interface{}{
				"name":          "timers/list",
				"tools_group":   "timers",
				"linuxctl_verb": "get",
				"description":   "List systemd timers and the units they trigger. Shows calendar and monotonic schedules, next and last trigger, persistence and the last result. Trigger times are in UTC. `never` means systemd reports no time. Filter by timer name with an optional leading or trailing `*` and by exact `active_state`. The worker needs access to the systemd bus. In a containerized deployment, a granted privileged worker can use the host's systemd bus. The default is text. Set `output_format` to `json` for an array.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"pattern":       map[string]interface{}{"type": "string", "description": "Wildcard on the timer name (e.g. 'apt*', '*.timer', '*daily*'); no other wildcards"},
						"active_state":  map[string]interface{}{"type": "string", "description": "Only timers in this active state (e.g. 'active', 'inactive', 'failed')"},
						"output_format": map[string]interface{}{"type": "string", "description": "'json' (also yaml/table/wide, which return the same JSON) for an array of objects; default is text"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root (needed inside a container to reach the host's systemd; needs a grant)"},
					},
					"required": []string{},
				},
			},
			map[string]interface{}{
				"name":          "logs/journal-control",
				"tools_group":   "logs",
				"linuxctl_verb": "journal",
				"description":   "Read accessible systemd journal entries with `journalctl`. By default, return the last 100 entries in text, oldest first. `reverse` shows newest first. Use `unit`, `since`, `until`, `boot` or `boot_offset` to narrow the selection. Set `output_format` to `json` for one JSON object per line. To find a literal substring in `MESSAGE`, pass `contains` instead of `lines`. Add `ignore_case` if needed. Search returns up to `max_matches` matches (default 20), a scanned count and a scan status in JSON. The scan reads up to 10,000 entries or 8 MiB. User permissions determine which entries are visible. Use a granted privileged worker to read the host journal in a containerized mcpd deployment.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"unit":          map[string]interface{}{"type": "string", "description": "Filter by systemd unit (e.g., 'kubelet.service')"},
						"lines":         map[string]interface{}{"type": "integer", "description": "Tail this many entries (default 100). Omit when using contains."},
						"contains":      map[string]interface{}{"type": "string", "description": "Find a literal substring in MESSAGE. Returns matching entries and scan status as JSON."},
						"regex":         map[string]interface{}{"type": "string", "description": textmatch.RegexDescription + " Matches the MESSAGE field."},
						"max_matches":   map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 100, "description": "Return up to this many recent matches (default 20). Requires contains."},
						"ignore_case":   map[string]interface{}{"type": "boolean", "description": "Match without regard to case. Requires contains."},
						"since":         map[string]interface{}{"type": "string", "description": "journalctl time syntax, e.g. '1 hour ago', 'today', '2026-09-29 10:00'"},
						"until":         map[string]interface{}{"type": "string", "description": "Filter logs until a specific time (e.g., 'yesterday', '12:00')"},
						"reverse":       map[string]interface{}{"type": "boolean", "description": "Output newest entries first"},
						"boot":          map[string]interface{}{"type": "boolean", "description": "Restrict output to the current boot (journalctl -b)"},
						"boot_offset":   map[string]interface{}{"type": "integer", "description": "Select a prior boot relative to the current one, e.g. -1 for the previous boot (implies boot)"},
						"output_format": map[string]interface{}{"type": "string", "description": "Default text. Use json for one JSON object per line. Searching with contains always returns a JSON object."},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root and join the host mount namespace - required in containerized deployments (needs a grant for this tool in mcp-sudo.yaml)"},
					},
				},
			},
			map[string]interface{}{
				"name":          "logs/dmesg",
				"tools_group":   "logs",
				"linuxctl_verb": "dmesg",
				"description":   "Read the kernel ring buffer using `dmesg --human`. Filter by a comma-separated list of levels such as `err,warn`. Returns plain text and marks when only the last 30 KiB is returned. If the host restricts dmesg access, use `privileged: true` with a grant in `mcp-sudo.yaml`. Use `logs/journal-control` for journal history.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"level":         map[string]interface{}{"type": "string", "description": "Comma-separated levels from emerg, alert, crit, err, warn, notice, info, debug (e.g. 'err,warn')"},
						"output_format": map[string]interface{}{"type": "string", "description": "Ignored - the reply is always plain text"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root - needed when kernel.dmesg_restrict=1. Needs a grant for this tool in mcp-sudo.yaml"},
					},
				},
			},
			map[string]interface{}{
				"name":          "logs/logins",
				"tools_group":   "logs",
				"linuxctl_verb": "logins",
				"description":   loginsDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"type":       map[string]interface{}{"type": "string", "enum": []string{"success", "failed"}, "description": "\"success\" (default, wraps `last`) or \"failed\" (wraps `lastb`)"},
						"limit":      map[string]interface{}{"type": "integer", "description": "Only return this many most recent entries"},
						"user":       map[string]interface{}{"type": "string", "description": "Only return entries for this username"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root - typically required for type \"failed\". Needs a grant for this tool in mcp-sudo.yaml"},
					},
				},
			},
			map[string]interface{}{
				"name":          "kernel/system-control",
				"tools_group":   "kernel",
				"linuxctl_verb": "sysctl",
				"description":   "Read or change a Linux kernel parameter under `/proc/sys`. Pass `key` as a dotted name or path. A directory key reads its subtree. Use `read_all: true` without a key to read all entries in a potentially large response. To write a single-line `value`, the call needs `privileged: true` and a grant. The key must also match any `sysctl.write_keys` restrictions in the grant. Writes change the running kernel and do not edit persistent configuration. Returns text in `key = value` form.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"key":        map[string]interface{}{"type": "string", "description": "Kernel parameter name, dotted (net.ipv4.ip_forward) or slash form (net/ipv4/conf/eth0.100/rp_filter). A directory (e.g. net.ipv4) reads its whole subtree."},
						"value":      map[string]interface{}{"type": "string", "description": "Single-line value to write. A write requires a root grant and must match any sysctl.write_keys restrictions. Omit to read."},
						"read_all":   map[string]interface{}{"type": "boolean", "description": "Only when key is empty: read every parameter (thousands of lines, uncapped)"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root - required for writes. Needs a grant for this tool in mcp-sudo.yaml"},
					},
				},
			},
			map[string]interface{}{
				"name":          "cpu/list",
				"tools_group":   "cpu",
				"linuxctl_verb": "get",
				"description":   "Read logical CPU information from `/proc/cpuinfo`. The default text includes the processor count and available details from the first processor. JSON returns one record per logical processor, using architecture-specific field names from the kernel. The `topology_only` option has no effect. Use `cpu/load-average` for load and `system/activity` for live CPU sampling.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"topology_only": map[string]interface{}{"type": "boolean", "description": "Has no effect: accepted but ignored, the output is the same"},
					},
				},
			},
			map[string]interface{}{
				"name":          "cpu/load-average",
				"tools_group":   "cpu",
				"linuxctl_verb": "load-average",
				"description":   "Read the 1-, 5- and 15-minute Linux load averages. Load counts runnable and uninterruptible tasks. Compare it with the logical CPU count from `cpu/list`. The default is text. JSON returns `1_min`, `5_min` and `15_min`. Use `processes/top` for per-process CPU use or `system/activity` for live CPU sampling.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"}},
				},
			},
			map[string]interface{}{
				"name":          "disks/list",
				"tools_group":   "disks",
				"linuxctl_verb": "get",
				"description":   "List disks, partitions and logical block devices as a tree, similar to `lsblk`. Shows device type, size, read-only and removable flags, and visible mount points. Set `all` to include empty devices and RAM disks. The default size unit is bytes. Use `human_readable` for sizes such as `60G`. JSON returns a `blockdevices` array with nested `children` and `size_bytes`. A granted privileged worker can see the host's mount points in a containerized deployment. Use `disks/free` for space and inodes, `disks/mounts` for mounts and `disks/performance` for I/O.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"human_readable": map[string]interface{}{"type": "boolean", "description": "SIZE like lsblk (60G); default is bytes (lsblk -b)"},
						"output_format":  map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"all":            map[string]interface{}{"type": "boolean", "description": "Include empty devices and RAM disks (lsblk -a)"},
						"privileged":     map[string]interface{}{"type": "boolean", "description": "Run as root - in containerized deployments, reads the host's mount table for MOUNTPOINTS"},
					},
				},
			},
			map[string]interface{}{
				"name":          "disks/mounts",
				"tools_group":   "disks",
				"linuxctl_verb": "mounts",
				"description":   mountsDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"fs_type":       map[string]interface{}{"type": "string", "description": "Exact filesystem type, no globs (e.g. 'ext4', 'overlay', 'tmpfs')"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
				},
			},
			map[string]interface{}{
				"name":          "disks/performance",
				"tools_group":   "disks",
				"linuxctl_verb": "performance",
				"description":   "Read block device I/O from `/proc/diskstats`. With neither `count` nor `interval_seconds`, return a snapshot of cumulative operation, sector and time counters, plus current in-flight I/O. The snapshot defaults to a text table and supports JSON or YAML. Supply `count` or `interval_seconds` for interval reports with elapsed time, operation and byte rates, and average read and write latency when available. Each option defaults to 1 in sampling mode. Their product is limited to 20 seconds. Interval output is JSON by default and also supports YAML. Set `device` to an exact block device name, or omit it to list devices other than loop and RAM devices.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"count":            map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 10, "description": "Number of interval reports; defaults to one in sampling mode"},
						"interval_seconds": map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 10, "description": "Seconds between reads, default one; count times interval must be at most 20 seconds"},

						"output_format": map[string]interface{}{"type": "string", "description": "Use json or yaml for structured output. The default is text for a snapshot and JSON for interval samples."},
						"device":        map[string]interface{}{"type": "string", "description": "Block device name such as 'sda' (see disks/list); omit for all except loop* and ram*"},
					},
				},
			},
			map[string]interface{}{
				"name":          "disks/health",
				"tools_group":   "disks",
				"linuxctl_verb": "health",
				"description":   "Read SMART data for one block device with `smartctl` from the smartmontools package. Pass a device name such as `sda` or `nvme0n1`. Use `disks/list` to find names. Reading SMART usually needs a root grant. Returns the JSON emitted by `smartctl`, even when its exit status reports a drive problem. Inspect the status fields in the response. Some devices do not expose SMART data. Use `disks/performance` for I/O counters and rates.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device":     map[string]interface{}{"type": "string", "description": "Bare kernel device name such as 'sda' or 'nvme0n1' (never a path)"},
						"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root - required to read SMART data. Needs a grant for this tool in mcp-sudo.yaml"},
					},
					"required": []string{"device"},
				},
			},
			map[string]interface{}{
				"name":          "disks/raid",
				"tools_group":   "disks",
				"linuxctl_verb": "raid",
				"description":   "Read Linux software RAID status from `/proc/mdstat`. Returns JSON with the source, its availability and an array of RAID devices. Reports array state, member flags, degraded count and recovery progress when Linux exposes them. An available source with an empty array means there are no RAID arrays listed.",
				"inputSchema":   map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
			},
			map[string]interface{}{
				"name":          "disks/partitions",
				"tools_group":   "disks",
				"linuxctl_verb": "partitions",
				"description":   "List partitions with their number, first sector and size in sectors and bytes, using 512 bytes per sector. To filter, pass the parent disk name such as `sda` or `nvme0n1`. A named disk with no partitions returns an error. The default is a text table. A nonempty `output_format` returns a JSON array. Use `disks/list` for block device names and `disks/mounts` for mounted filesystems.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device": map[string]interface{}{"type": "string", "description": "Parent disk name such as 'sda' or 'nvme0n1' (not a partition); omit for all disks"},
					},
				},
			},
			map[string]interface{}{
				"name":          "network/firewall",
				"tools_group":   "network",
				"linuxctl_verb": "firewall",
				"description":   "Inspect firewall configuration visible in the worker's network namespace. Reports UFW and firewalld and distinguishes nftables from legacy IPv4 and IPv6 iptables. JSON marks unavailable or inaccessible managers and backends separately from those with no rules. The default `summary` view gives counts. Use `rules` for rules and manager details. Visibility depends on installed tools, permissions and the worker's network namespace.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"view":       map[string]interface{}{"type": "string", "enum": []string{"summary", "rules"}, "description": "Summary counts (default) or native rules and manager details"},
					"privileged": map[string]interface{}{"type": "boolean", "description": "Run as root with a network/firewall grant. The worker also needs access to its network namespace."},
				}},
			},
			map[string]interface{}{
				"name":          "network/trace-path",
				"tools_group":   "network",
				"linuxctl_verb": "trace-path",
				"description":   "Trace the network path to a hostname or IP address with the external `traceroute` command. It sends probes and returns the command's text output. A `*` marks a probe without a reply. The default hop limit comes from `traceroute`, usually 30. Set `max_hops` to limit the path within the worker timeout. Use `network/icmp-ping` for ICMP reachability or `network/tcp-connect` to check a TCP port.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"host":     map[string]interface{}{"type": "string", "description": "Target hostname or IP address"},
						"max_hops": map[string]interface{}{"type": "integer", "description": "Maximum hops, capped at 255. If omitted, use traceroute's default."},
					},
					"required": []string{"host"},
				},
			},
			map[string]interface{}{
				"name":          "system/os-release",
				"tools_group":   "system",
				"linuxctl_verb": "os-release",
				"description":   "Read Linux distribution details from the worker's `/etc/os-release` and kernel information from uname. When the worker runs inside a container, `/etc/os-release` describes that image. The default is text. JSON returns `os_release` with the raw file and `kernel` with the uname line.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"}},
				},
			},
			map[string]interface{}{
				"name":          "system/activity",
				"tools_group":   "system",
				"linuxctl_verb": "activity",
				"description":   "Sample live CPU, load, memory, paging, disk or network activity visible to the worker. Choose a `view`, or use the default `vmstat` view. The call takes a baseline and returns JSON interval samples with timestamps, elapsed time, gauges and rates where available. `count` and `interval_seconds` both default to 1 and their product is limited to 20 seconds. Network figures are scoped to the worker's network namespace. Use `disks/performance` for disk-specific sampling.",
				"inputSchema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"view":             map[string]interface{}{"type": "string", "enum": []string{"vmstat", "cpu", "load", "memory", "paging", "disk", "network"}, "description": "Select the activity view, default vmstat"},
					"count":            map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 10, "description": "Number of interval samples, default 1"},
					"interval_seconds": map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 10, "description": "Seconds between samples, default 1. Count times interval must not exceed 20 seconds."},
				}},
			},
			map[string]interface{}{
				"name":          "system/packages",
				"tools_group":   "system",
				"linuxctl_verb": "packages",
				"description":   pkgDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"view":          map[string]interface{}{"type": "string", "enum": []string{"installed", "upgradable"}, "description": "Installed packages by default. Use upgradable to inspect cached APT or APK updates."},
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"name":          map[string]interface{}{"type": "string", "description": "Only packages whose name matches this glob or exact name (e.g. 'openssh-*', '*ssl*', 'curl')"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
				},
			},
			map[string]interface{}{
				"name":          "users/sessions",
				"tools_group":   "users",
				"linuxctl_verb": "sessions",
				"description":   "Read current login sessions from systemd-logind over the system bus. Returns a JSON array with session ID, account and, where available, seat, terminal, login time and remote source. `details_available: false` marks a session whose details could not be read. Use `logs/logins` for login records.",
				"inputSchema":   map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
			},
			map[string]interface{}{
				"name":          "users/list",
				"tools_group":   "users",
				"linuxctl_verb": "get",
				"description":   usersDesc,
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
						"min_uid":       map[string]interface{}{"type": "integer", "description": "Only include users with UID >= this value (e.g. 1000 to exclude system accounts)"},
						"privileged":    map[string]interface{}{"type": "boolean", "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused"},
					},
				},
			},
			map[string]interface{}{
				"name":          "auth/sudo-rules",
				"tools_group":   "auth",
				"linuxctl_verb": "sudo-rules",
				"description":   "Show the calling account's current root grants for tools and resources from `mcp-sudo.yaml`, with restrictions such as paths, containers, prune targets, network destinations and sysctl keys. Use this before a privileged call or to check why a grant was refused. The default is text with the grants as JSON. Set `output_format` to `json` for the grants alone, or `{}` when there are no grants.",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"}},
				},
			},
		},
	}
	// Every tool is listed for every user; a call the user's grant does not
	// allow is refused with an error naming the missing grant (FR-020).
	toolsList["tools"] = append(toolsList["tools"].([]interface{}), dockerTools()...)
	toolsList["tools"] = append(toolsList["tools"].([]interface{}), cronTools()...)
	toolsList["tools"] = append(toolsList["tools"].([]interface{}), map[string]interface{}{
		"name":          "daemon/reload-config",
		"tools_group":   "daemon",
		"linuxctl_verb": "reload",
		"description":   "Validate and apply changes from `daemon.yaml`, `users.yaml` and `mcp-sudo.yaml`. Reloads users and tokens, grants, rate limits, tool timeouts and logging. If validation fails, the active configuration stays in place. Removing a user or changing a token closes that user's current sessions, which may include the caller's session. Listener, TLS, Docker socket and container worker settings still require a restart. Takes no arguments and requires an `allowed: true` grant for `daemon/reload-config`. Returns a text summary. Use `auth/sudo-rules` to verify the active grants.",
		"inputSchema": map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	})

	annotateTools(toolsList["tools"].([]interface{}))
	resp.Result = toolsList

}

// redactArgs returns a JSON representation of tool call arguments with
// sensitive-looking fields masked, so the [TOOL CALL] log line can't leak
// secrets or raw file content (e.g. files/create content, network/curl
// Authorization headers) into the daemon's plaintext logs.
func redactArgs(raw json.RawMessage) string {
	var args interface{}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "<unparseable arguments>"
	}
	redacted, err := json.Marshal(redactValue(args))
	if err != nil {
		return "<unparseable arguments>"
	}
	return string(redacted)
}

// redactValue masks sensitive-looking keys at any depth - network/curl's
// "headers": {"Authorization": ...} is nested one level down, which a
// top-level-only check missed.
func redactValue(v interface{}) interface{} {
	sensitiveSubstrings := []string{"password", "token", "secret", "authorization", "cookie", "content", "body", "data", "header", "value", "key"}
	switch t := v.(type) {
	case map[string]interface{}:
		for k, val := range t {
			lk := strings.ToLower(k)
			masked := false
			for _, s := range sensitiveSubstrings {
				if strings.Contains(lk, s) {
					t[k] = "<redacted>"
					masked = true
					break
				}
			}
			if !masked {
				t[k] = redactValue(val)
			}
		}
		return t
	case []interface{}:
		for i := range t {
			t[i] = redactValue(t[i])
		}
		return t
	}
	return v
}

func (h *RPCHandler) HandleToolsCall(session *Session, req JSONRPCRequest, resp *JSONRPCResponse) {
	// One snapshot per request: a concurrent reload can't change the rules
	// between the authorization check and the call it authorizes.
	sudoCfg := h.Sudo()
	var params CallToolParams
	if err := json.Unmarshal(req.Params, &params); err == nil {

		start := time.Now()
		loggedArgs := redactArgs(params.Arguments) // before the path/policy rewrites below
		if params.Name == config.HostExecTool {
			loggedArgs = "(command arguments omitted)"
		}

		toolRes := ToolResult{}
		var resultText string
		var execErr error
		var cronAudit []any
		defer func() {
			logToolCall(session, params, loggedArgs, start, execErr, resp.Error != nil, resultText, cronAudit...)
		}()

		standardWorkers := map[string]bool{
			"files/list":            true,
			"files/compress":        true,
			"files/decompress":      true,
			"files/archive-extract": true,
			"files/archive-create":  true,
			"files/archive-read":    true,
			"files/read":            true,
			"files/create":          true,
			"files/update":          true,
			"lvm/pvs":               true,
			"lvm/vgs":               true,
			"lvm/lvs":               true,
			"files/find":            true,
			"files/deleted-open":    true,
			"files/filetype":        true,
			"files/chmod":           true,
			"files/chown":           true,
			"services/manage":       true,
			"services/list":         true,
			"timers/list":           true,
			"logs/journal-control":  true,
			"logs/dmesg":            true,
			"logs/logins":           true,
			"kernel/system-control": true,
			"disks/free":            true,
			"disks/usage":           true,
			"disks/list":            true,
			"disks/mounts":          true,
			"disks/performance":     true,
			"disks/health":          true,
			"disks/raid":            true,
			"disks/partitions":      true,
			"processes/list":        true,
			"processes/top":         true,
			"processes/delete":      true,
			"network/connections":   true,
			"network/nslookup":      true,
			"network/curl":          true,
			"network/arp":           true,
			"network/ping":          true,
			"network/certificate":   true,
			"network/tcp-connect":   true,
			"network/icmp-ping":     true,
			"network/firewall":      true,
			"network/trace-path":    true,
			"memory/usage":          true,
			"cpu/list":              true,
			"cpu/load-average":      true,
			"system/os-release":     true,
			"system/activity":       true,
			"system/packages":       true,
			"users/sessions":        true,
			"users/list":            true,
			"docker/containers":     true,
			"docker/manage":         true,
			"docker/logs":           true,
			"docker/exec":           true,
			"docker/images":         true,
			"docker/volumes":        true,
			"docker/networks":       true,
			"docker/prune":          true,
		}

		if params.Name == "daemon/reload-config" {
			// Runs in the master: it only re-reads mcpd's own config files.
			if !sudoCfg.CanRunAsRoot(session.User, params.Name) {
				execErr = fmt.Errorf("user %s is not authorized to run %s (grant it in mcp-sudo.yaml)", session.User, params.Name)
			} else if h.ReloadConfig == nil {
				execErr = fmt.Errorf("config reload is not available")
			} else {
				resultText, execErr = h.ReloadConfig(session.User)
			}

		} else if params.Name == "auth/sudo-rules" {
			// No need to spawn an isolated worker to read our own memory config
			resultText, execErr = sudorules.SudoRules(params.Arguments, session.User, sudoCfg)

		} else if params.Name == config.HostExecTool {
			var call hostexec.Request
			call, execErr = hostexec.Parse(params.Arguments)
			if execErr == nil {
				execErr = sudoCfg.CheckHostExec(session.User, call.Path, call.Args, call.Privileged)
			}
			if execErr == nil {
				execErr = hostexec.CheckExecutable(call.Path)
			}
			if execErr == nil {
				resultText, execErr = worker.SpawnWorker(session.User, params.Name, params.Arguments, call.Privileged, sudoCfg, h.timeoutFor(params.Name))
			}
		} else if params.Name == config.CronTool {
			// Whose crontab, and whether this caller may, is decided here; the
			// worker only carries out the prepared call (see cron.go).
			plan, err := prepareCronCall(sudoCfg, session.User, params.Arguments, false)
			if err != nil {
				execErr = err
			} else {
				if plan.Write {
					cronAudit = cronAuditAttrs(plan.Args, plan.Target)
				}
				resultText, execErr = worker.SpawnWorker(session.User, params.Name, plan.Args, plan.Privileged, sudoCfg, h.timeoutFor(params.Name))
			}

		} else if standardWorkers[params.Name] {

			// Standard privileged check payload
			var baseArgs struct {
				Privileged bool   `json:"privileged"`
				Path       string `json:"path"`
			}
			_ = json.Unmarshal(params.Arguments, &baseArgs)

			// Docker tools are root or nothing, and the daemon - not the
			// caller - supplies the socket path and the containers allowlist.
			if config.DockerTools[params.Name] {
				baseArgs.Privileged = true
				params.Arguments, execErr = prepareDockerCall(sudoCfg, session.User, params.Name, params.Arguments)
			}

			// Paths are absolute: a relative one would be resolved against
			// the worker's working directory, which no one intends.
			if (config.PathTools[params.Name] || params.Name == "files/stat") && baseArgs.Path != "" && !strings.HasPrefix(baseArgs.Path, "/") {
				execErr = fmt.Errorf("path must be absolute, got %q", baseArgs.Path)
			}

			// Over stdio root is never available: say so before the path
			// check below answers as if a grant were merely missing.
			if execErr == nil && baseArgs.Privileged && worker.NoRoot {
				execErr = worker.ErrNoRoot
			}

			// _no_follow is the daemon's to set, never the caller's.
			params.Arguments = withoutKey(params.Arguments, "_no_follow")

			// Tools with a path argument, run as root, are limited to their
			// grant's paths - no paths, no root (see config.PathTools).
			allowedPaths := sudoCfg.GetAllowedPaths(session.User, params.Name)
			if params.Name == "files/deleted-open" && baseArgs.Privileged && execErr == nil && !config.CoversRoot(allowedPaths) {
				execErr = fmt.Errorf("user %s needs a paths grant covering / for a privileged deleted-open scan", session.User)
			}
			if execErr == nil && baseArgs.Privileged && (params.Name == "files/compress" || params.Name == "files/decompress" || params.Name == "files/archive-create" || params.Name == "files/archive-extract") {
				sourceField := "source"
				if params.Name == "files/archive-extract" {
					sourceField = "path"
				}
				params.Arguments, execErr = authorizeTransformPaths(params.Arguments, allowedPaths, sourceField)
			} else if execErr == nil && config.PathTools[params.Name] && params.Name != "files/deleted-open" && baseArgs.Privileged {
				checkPath := baseArgs.Path
				if checkPath == "" && params.Name == "files/find" {
					checkPath = "/" // files/find's own default
				}
				cleanPath, allowed := config.PathAllowed(checkPath, allowedPaths)
				if !allowed {
					execErr = fmt.Errorf("user %s is not authorized to run %s on path %s as root", session.User, params.Name, baseArgs.Path)
				} else {
					// Hand the worker exactly the path that was authorized,
					// not the raw one - so no later resolution step can
					// reinterpret it differently from the check.
					var argMap map[string]interface{}
					if err := json.Unmarshal(params.Arguments, &argMap); err == nil {
						argMap["path"] = cleanPath
						// A lexical path check says nothing about where a
						// symlink under an allowed directory leads. Unless the
						// grant covers "/" anyway, the worker must not follow
						// symlinks in any component of the path.
						if !config.CoversRoot(allowedPaths) {
							argMap["_no_follow"] = true
						}
						if b, err := json.Marshal(argMap); err == nil {
							params.Arguments = b
						}
					}
				}
			}

			// kernel/system-control writes are checked here, in the master,
			// against the user's sysctl policy - the worker never runs for a
			// refused write.
			if params.Name == "kernel/system-control" && execErr == nil {
				// Decoded with the worker's own parser, and a decode error
				// refuses the call: a lenient decode that dropped a field
				// it couldn't parse (e.g. a numeric value) would skip the
				// policy check while the worker still performed the write.
				sc, err := systemcontrol.ParseArgs(params.Arguments)
				if err != nil {
					execErr = err
				} else if sc.Key != "" && sc.Value != "" {
					if ok, reason := sudoCfg.CanWriteSysctl(session.User, systemcontrol.NormalizeKey(sc.Key)); !ok {
						execErr = fmt.Errorf("%s", reason)
					}
				}
			}

			// Outbound network tools get this user's per-tool network
			// policy injected by the daemon - always set or removed here,
			// so a caller can never supply their own "_network_policy".
			switch params.Name {
			case "network/curl", "network/ping", "network/tcp-connect", "network/icmp-ping", "network/certificate":
				var argMap map[string]interface{}
				if err := json.Unmarshal(params.Arguments, &argMap); err == nil {
					if argMap == nil {
						argMap = make(map[string]interface{})
					}
					delete(argMap, "_network_policy")
					pol := sudoCfg.NetworkPolicy(session.User, params.Name)
					if pol == nil && params.Name == "network/certificate" {
						pol = sudoCfg.NetworkPolicy(session.User, "network/curl")
						if pol == nil {
							pol = sudoCfg.NetworkPolicy(session.User, "network/tcp-connect")
						}
					}
					if pol == nil && (params.Name == "network/tcp-connect" || params.Name == "network/icmp-ping" || params.Name == "network/certificate") {
						pol = sudoCfg.NetworkPolicy(session.User, "network/ping")
					}
					if pol != nil {
						argMap["_network_policy"] = pol
					}
					if b, err := json.Marshal(argMap); err == nil {
						params.Arguments = b
					}
				}
			}

			// Resolve execution timeout (check tool override, fallback to global worker default)
			executionTimeout := h.timeoutFor(params.Name)

			if execErr == nil {
				// Use the Ephemeral Worker Spawner with caching for heavy tools
				if params.Name == "disks/usage" {
					cacheKey := fmt.Sprintf("%s:%s:%t", session.User, string(params.Arguments), baseArgs.Privileged)

					h.CacheMu.RLock()
					entry, ok := h.RpcCache[cacheKey]
					h.CacheMu.RUnlock()

					if ok && time.Now().Before(entry.ExpiresAt) {
						resultText = entry.Result
					} else {
						v, err, _ := h.RequestGroup.Do(cacheKey, func() (interface{}, error) {
							res, exErr := worker.SpawnWorker(session.User, params.Name, params.Arguments, baseArgs.Privileged, sudoCfg, executionTimeout)
							if exErr == nil {
								h.CacheMu.Lock()
								h.RpcCache[cacheKey] = CacheEntry{
									Result:    res,
									ExpiresAt: time.Now().Add(60 * time.Second),
								}
								h.CacheMu.Unlock()
							}
							return res, exErr
						})

						if err != nil {
							execErr = err
						} else {
							resultText = v.(string)
						}
					}
				} else {
					resultText, execErr = worker.SpawnWorker(session.User, params.Name, params.Arguments, baseArgs.Privileged, sudoCfg, executionTimeout)
				}
			}

		} else {
			resp.Error = map[string]interface{}{"code": -32601, "message": "Tool not found"}
		}

		if resp.Error == nil {
			if execErr != nil {
				toolRes.IsError = true
				toolRes.Content = append(toolRes.Content, struct {
					Type string `json:"type"`
					Text string `json:"text"`
				}{Type: "text", Text: execErr.Error()})
			} else {
				toolRes.Content = append(toolRes.Content, struct {
					Type string `json:"type"`
					Text string `json:"text"`
				}{Type: "text", Text: resultText})
			}
			resp.Result = toolRes
		}

	} else {
		resp.Error = map[string]interface{}{"code": -32602, "message": "Invalid params"}
	}
}

// mutatingTools change the host (or, for kernel/system-control, do when
// given a value). Their calls are audit-logged whatever the log level.
// daemon/reload-config audits itself, with the list of changes.
var mutatingTools = map[string]bool{
	"files/create": true, "files/update": true, "files/chmod": true, "files/chown": true,
	"processes/delete": true, "services/manage": true,
	// docker/exec runs arbitrary code inside a container, so it is audited
	// whether or not the command it ran changed anything.
	"docker/manage": true, "docker/exec": true,
	// docker/prune deletes objects nobody named, so it is audited with the
	// target and - uniquely - a one-line summary of what it reclaimed.
	"docker/prune": true,
}

// logToolCall writes one line per tool call: an audit line for calls that
// change something, otherwise an info line (warn when the call was denied).
// Arguments are redacted; tool output is never logged.
func logToolCall(session *Session, params CallToolParams, loggedArgs string, start time.Time, execErr error, rpcErr bool, resultText string, extra ...any) {
	var a struct {
		Privileged bool            `json:"privileged"`
		Value      json.RawMessage `json:"value"`
	}
	_ = json.Unmarshal(params.Arguments, &a)
	attrs := []any{"user", session.User, "session", session.ID, "tool", params.Name, "privileged", a.Privileged,
		"duration_ms", time.Since(start).Milliseconds(), "ok", execErr == nil && !rpcErr, "args", loggedArgs}
	// The one exception to "tool output is never logged": what a prune
	// deleted is the whole point of auditing it, and the summary line names
	// no content - only counts and bytes.
	if params.Name == "docker/prune" && execErr == nil {
		attrs = append(attrs, "reclaimed", pruneSummary(resultText))
	}
	attrs = append(attrs, extra...) // e.g. a crontab write: target, size, lines, hash
	if execErr != nil {
		msg := execErr.Error()
		if len(msg) > 200 {
			msg = msg[:200] + "..."
		}
		attrs = append(attrs, "error", msg)
	}
	mutating := mutatingTools[params.Name] ||
		(params.Name == "kernel/system-control" && len(a.Value) > 0 && string(a.Value) != "null") ||
		(params.Name == config.CronTool && len(extra) > 0)
	switch {
	case mutating:
		logging.Audit("tool call", attrs...)
	case execErr != nil && strings.Contains(execErr.Error(), "not authorized"):
		logging.Warn("tool call denied", attrs...)
	default:
		logging.Info("tool call", attrs...)
	}
}

// pruneSummary reduces docker/prune's answer to the one line worth auditing:
// the kind reclaimed, how many objects went, and how many bytes came back.
func pruneSummary(resultText string) string {
	// Any structured output_format answers as one JSON line that holds every
	// deleted object's ID - summarize it from the counts, or the "no content"
	// promise above holds only for the text format.
	if strings.HasPrefix(strings.TrimSpace(resultText), "{") {
		var r struct {
			Target    string `json:"target"`
			Count     int    `json:"count"`
			Reclaimed int64  `json:"space_reclaimed_bytes"`
		}
		if err := json.Unmarshal([]byte(resultText), &r); err == nil {
			return fmt.Sprintf("%s: %d removed, %d bytes", r.Target, r.Count, r.Reclaimed)
		}
	}
	// The text format is one header line followed by the deleted objects'
	// own names, indented - the header alone is the summary.
	for _, line := range strings.Split(resultText, "\n") {
		if line == "" || strings.HasPrefix(line, " ") {
			continue
		}
		return strings.TrimSpace(line)
	}
	return ""
}

// withoutKey returns the JSON object args without key (args unchanged if
// it isn't an object or lacks key).
func withoutKey(args json.RawMessage, key string) json.RawMessage {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(args, &m); err != nil {
		return args
	}
	if _, ok := m[key]; !ok {
		return args
	}
	delete(m, key)
	b, err := json.Marshal(m)
	if err != nil {
		return args
	}
	return b
}
