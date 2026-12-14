# Check GitHub Actions workflows with actionlint.

spec = {
    "api": 1,
    "runs": ["actionlint"],
    "name": "actionlint",
    "phase": "lint",
    "scope": "files",
    "files": [".github/workflows/*.yml", ".github/workflows/*.yaml"],
    "settings": {"args": {"type": "args", "reserved": {
        "format": "-format is set by onelint",
        "pyflakes": "-pyflakes selects an executable to run; actionlint runs pyflakes from PATH",
        "init-config": "-init-config prevents actionlint from checking workflows",
        "shellcheck": "-shellcheck selects an executable to run; actionlint runs shellcheck from PATH",
        "version": "-version prevents actionlint from checking workflows",
    }}},
    "config_flag": "-config-file=",
}

def check(settings, target):
    args = settings.args + ["-format={{json .}}"]
    cmd = command(["actionlint"] + args, files = target.files)

    # Exit 1 means problems were printed. Exits 2 and 3 indicate usage and fatal errors,
    # including invalid configuration.
    return [run(cmd, issue_exits = [1])]

def findings(result, settings):
    # Each command batch writes its own JSON array or null.
    return [
        finding(
            file = item.get("filepath"),
            line = item["line"],
            col = item["column"],
            rule = item["kind"],
            message = item["message"],
            snippet = (item.get("snippet") or "").splitlines(),
        )
        for item in json_records(result.stdout)
    ]
