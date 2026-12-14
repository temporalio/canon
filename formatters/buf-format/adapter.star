# Format selected .proto files from their top-level Buf workspace or module.
spec = {
    "api": 1,
    "runs": ["buf"],
    "name": "buf-format",
    "phase": "format",
    "scope": "module",
    "files": ["**/*.proto"],
    "requires": ["buf.yaml", "buf.work.yaml"],
    "settings": {"args": {"type": "args", "reserved": {
        flag: "onelint controls buf format output"
        for flag in ("w", "d", "o", "write", "diff", "output", "exit-code")
    }}},
}

_CONFIG_GLOBS = ["**/buf.yaml", "**/buf.work.yaml"]
_ISSUES_EXIT = 100  # Buf's exit code for formatting differences.

def _workspace_files(target):
    # Git's inventory supplies configs excluded from the selection, including
    # ancestor workspaces above the working directory.
    configs = target.match(_CONFIG_GLOBS, inventory = "listed") + target.match(_CONFIG_GLOBS, inventory = "repo")
    roots = path.outermost([path.dir(file) for file in configs])
    files = {}

    # Discovery uses the full selection, while --path follows the changed
    # scope and keeps the order in which the target lists the files.
    for file in target.match(spec["files"]):
        for root in roots:
            if path.within(root, file):
                files.setdefault(root, []).append(file)
                break
    return files

def check(settings, target):
    # A compile error exits 100 like a formatting difference.
    return [run(cmd, issue_exits = [_ISSUES_EXIT]) for cmd in _commands(settings, target, ["-d", "--exit-code"])]

def fix(settings, target):
    return [run(cmd) for cmd in _commands(settings, target, ["-w"])]

def _commands(settings, target, flags):
    files = _workspace_files(target)
    args = ["buf", "format"] + settings.args + flags
    return [
        command(args, files = files[root], file_flag = "--path", dir = root)
        for root in sorted(files)
    ]
