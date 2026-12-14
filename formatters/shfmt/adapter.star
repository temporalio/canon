# Check or format the selected shell scripts with shfmt.

spec = {
    "api": 1,
    "runs": ["shfmt"],
    "name": "shfmt",
    "phase": "format",
    "scope": "files",
    "files": ["**/*.sh", "**/*.bash"],
    "settings": {"args": {
        "type": "args",
        "doc": "Extra command-line arguments. Any printer flag makes shfmt ignore .editorconfig.",
        "reserved": {
            flag: "onelint controls shfmt output"
            for flag in ("w", "write", "l", "list", "d", "diff", "f", "find")
        },
    }},
}

def check(settings, target):
    return [run(command(["shfmt"] + settings.args + ["-d"], files = target.files, unset = ["FORCE_COLOR"]), issue_exits = [1], diff = True)]

fix = check
