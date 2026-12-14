# ShellCheck checks selected .sh and .bash files. With no shell override,
# ShellCheck determines each script's dialect from its shebang or shell directive.

spec = {
    "api": 1,
    "runs": ["shellcheck"],
    "name": "shellcheck",
    "phase": "lint",
    "scope": "files",
    "files": ["**/*.sh", "**/*.bash"],
    "settings": {
        "args": {"type": "args", "reserved": ["f", "format"]},
        "shell": {"type": "string", "default": "", "doc": "Shell dialect override.", "choices": ["", "sh", "bash", "dash", "ksh", "busybox"]},
        "severity": {"type": "string", "default": "", "doc": "Minimum severity to report.", "choices": ["", "error", "warning", "info", "style"]},
    },
}

def check(settings, target):
    args = list(settings.args)
    if settings.shell:
        args.extend(["--shell", settings.shell])
    if settings.severity:
        args.extend(["--severity", settings.severity])

    # The report parser expects json1. Set the format after user flags.
    args.append("--format=json1")
    cmd = command(["shellcheck"] + args, files = target.files)

    # Exit 1 counts as findings only when a report contains comments.
    return [run(cmd, issue_exits = [1])]

def findings(result, settings):
    out = []

    # Each command batch emits its own json1 object.
    for report in json_records(result.stdout):
        comments = report.get("comments")
        if comments == None:
            continue
        if type(comments) != "list":
            fail("reading shellcheck output: expected a JSON comments array")
        out.extend([
            finding(file = item.get("file"), line = item.get("line"), col = item.get("column"), rule = "SC%d" % item["code"], message = item["message"])
            for item in comments
        ])
    return out
