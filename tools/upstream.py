"""Flag upstream changes that need a driver regeneration review."""

import filecmp
import json
from pathlib import Path
import subprocess
import sys

import gorm


def go(*args):
    """Read module metadata without changing the generator's pins."""
    return json.loads(subprocess.check_output(
        ["go", *args], cwd=Path(__file__).resolve().parent / "generate"
    ))


def engine(version):
    """Locate the translated engine used by the generator."""
    return Path(go("mod", "download", "-json", "modernc.org/sqlite@" + version)["Dir"]) / "lib"


def changed(module, pinned, latest):
    """Ignore modernc driver-only releases when the engine is byte-identical."""
    if pinned == latest:
        return False
    if module != "modernc.org/sqlite":
        return True
    old, new = engine(pinned), engine(latest)
    files = {path.relative_to(base) for base in (old, new) for path in base.rglob("*") if path.is_file()}
    return any(not (old / path).is_file() or not (new / path).is_file()
               or not filecmp.cmp(old / path, new / path, shallow=False) for path in files)


def main():
    """Check every input so one run reports all updates."""
    pins = {item["Path"]: item["Version"] for item in go("mod", "edit", "-json")["Require"]}
    pins[gorm.MODULE] = gorm.VERSION
    review = False
    for module in ("modernc.org/sqlite", "github.com/glebarez/go-sqlite", gorm.MODULE):
        latest = go("list", "-m", "-json", module + "@latest")["Version"]
        print(f"{module} pinned {pins[module]}, latest {latest}")
        if changed(module, pins[module], latest):
            print(f"::error::Review {module} {latest} and regenerate using MAINTAINING.md")
            review = True
    return int(review)


if __name__ == "__main__":
    sys.exit(main())
