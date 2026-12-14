# Format selected Starlark files with buildifier.
spec = {
    "api": 1,
    "runs": ["buildifier"],
    "name": "buildifier",
    "phase": "format",
    "scope": "files",
    "files": ["**/*.star"],
    "settings": {"args": {"type": "args", "reserved": [
        "--",
        "mode",
        "d",
        "diff_command",
        "multi_diff",
        "lint",
        "warnings",
        "type",
        "path",
        "format",
        "v",
        "r",
        "config",
        "h",
        "help",
        "version",
    ]}},
}

def _command(mode, settings, target):
    args = ["buildifier", "-type=bzl", "-config=off", "-mode=" + mode]
    return command(args + settings.args + ["--"], files = target.files)

def check(settings, target):
    # Buildifier writes its report to stderr.
    return [run(_command("check", settings, target), issue_exits = [4])]

def fix(settings, target):
    return [run(_command("fix", settings, target))]

def findings(result, settings):
    out = []
    suffix = " # reformat"
    for line in result.stderr.splitlines():
        if not line:
            continue

        # A later format difference can overwrite the exit status of a syntax error.
        if not line.endswith(suffix):
            fail("reading buildifier output: expected a reformat diagnostic")
        out.append(finding(file = line.removesuffix(suffix), message = "File needs reformatting."))
    return out
