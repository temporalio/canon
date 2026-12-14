_LEVELS = {"style": 0, "info": 1, "warning": 2, "error": 3}
_THRESHOLD_MESSAGE = "use settings.threshold to filter findings. onelint counts every reported finding regardless of the exit code"

spec = {
    "api": 1,
    "runs": ["hadolint"],
    "name": "hadolint",
    "phase": "lint",
    "scope": "files",
    "files": ["**/Dockerfile", "**/Dockerfile.*", "**/*.Dockerfile", "**/Containerfile"],
    # BuildKit's ignore file can share the Dockerfile's name.
    "skips": ["**/*.dockerignore"],
    "settings": {
        "args": {"type": "args", "reserved": {flag: _THRESHOLD_MESSAGE for flag in ("failure-threshold", "no-fail", "t")}},
        "threshold": {"type": "string", "default": "style", "choices": _LEVELS.keys(), "doc": "Lowest level to report: style, info, warning, or error."},
    },
}

def check(settings, target):
    threshold = settings.threshold

    # Hadolint still prints every level. Match its exit status to the filter below.
    flags = ["--failure-threshold=" + threshold] if threshold != "style" else []

    # Invalid configuration can also exit 1.
    return [run(command(["hadolint"] + settings.args + flags + ["--format=json"], files = target.files), issue_exits = [1])]

def findings(result, settings):
    # Each batch emits a separate JSON array on the same stdout stream.
    minimum = _LEVELS[settings.threshold]
    return [
        finding(file = item.get("file"), line = item.get("line"), col = item.get("column"), rule = item.get("code"), message = item["message"])
        for item in json_records(result.stdout)
        if _LEVELS.get(item.get("level"), 0) >= minimum
    ]
