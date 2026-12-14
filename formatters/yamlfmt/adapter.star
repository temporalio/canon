# Check or format the selected YAML files with yamlfmt.
#
# yamlfmt reads its configuration from .yamlfmt in the repository.

spec = {
    "api": 1,
    "runs": ["yamlfmt"],
    "name": "yamlfmt",
    "phase": "format",
    "scope": "files",
    "files": ["**/*.yaml", "**/*.yml"],
    "settings": {"args": {
        "type": "args",
        "doc": "Extra command-line arguments.",
        "reserved": {
            flag: "onelint controls yamlfmt output"
            for flag in ("lint", "dry", "in", "quiet", "conf", "global_conf", "version", "h", "help", "dstar", "exclude", "extensions", "gitignore_excludes", "gitignore_path")
        },
    }},
}

def _command(mode, settings, target):
    return command(["yamlfmt"] + mode + settings.args + ["--"], files = target.files)

def check(settings, target):
    # yamlfmt exits 1 when a file needs formatting. Its report is a side-by-side
    # diff, not one that can be applied, so the findings come from the file names.
    return [run(_command(["-lint"], settings, target), issue_exits = [1])]

def fix(settings, target):
    return [run(_command([], settings, target))]

def findings(result, settings):
    out = []
    for line in result.stdout.splitlines():
        if line.endswith(":") and not line.startswith((" ", "-", "+")) and line != "The following formatting differences were found:":
            out.append(finding(file = line.removesuffix(":"), message = "File needs reformatting."))
    return out
