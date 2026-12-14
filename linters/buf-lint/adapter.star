spec = {
    "api": 1,
    "runs": ["buf"],
    "name": "buf-lint",
    "phase": "lint",
    "scope": "module",
    "files": ["**/*.proto"],
    "requires": ["buf.yaml", "buf.work.yaml"],
    # Buf reads each module's buf.yaml. Pass repeated --path in args.
    "settings": {"args": {"type": "args", "reserved": {
        "config": "--config selects a configuration that can name plugins to run; use each module's buf.yaml",
    }}},
    "findings": {"blocking_rules": ["COMPILE"]},
}

_CONFIG_GLOBS = ["**/buf.yaml", "**/buf.work.yaml"]

def _has_file(root, files):
    for file in files:
        if path.within(root, file):
            return True
    return False

def _roots(target):
    # Git's inventory includes configs that selection left out or that live above the work dir.
    configs = target.match(_CONFIG_GLOBS, inventory = "listed") + target.match(_CONFIG_GLOBS, inventory = "repo")

    # A workspace owns its nested module configs.
    return path.outermost([path.dir(file) for file in configs])

def check(settings, target):
    protos = target.match(spec["files"], inventory = "repo")
    changes = None
    if target.changed_only:
        # Any remaining proto can import a deleted file, even if it was excluded.
        protos += target.match(spec["files"], inventory = "listed")
        changes = target.match(spec["files"], inventory = "changed")
    roots = [root for root in _roots(target) if _has_file(root, protos) and (changes == None or _has_file(root, changes))]
    args = ["buf", "lint"] + settings.args + ["--error-format=json"]
    return [run(command(args, dir = root), issue_exits = [100]) for root in roots]

def findings(result, settings):
    # Buf emits one object per line.
    return [
        finding(
            file = item.get("path"),
            line = item.get("start_line"),
            col = item.get("start_column"),
            rule = item.get("type"),
            message = item["message"],
        )
        for item in json_records(result.stdout)
    ]
