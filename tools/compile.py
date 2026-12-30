"""Alternate fresh driver builds, rejecting samples with unexpected cache hits or misses."""
from datetime import datetime
import json
import os
from pathlib import Path
import shutil
from statistics import median
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
STOCK = "github.com/glebarez/go-sqlite"
DRIVER = "goforj.dev/sqlite"
ENGINE = "modernc.org/sqlite/lib"


def compilation_cpu_seconds(actions):
    """Go omits zero CmdUser and CmdSys durations from individual build actions."""
    total = sum(a.get("CmdUser", 0) + a.get("CmdSys", 0) for a in actions)
    if total <= 0:
        raise ValueError("No CPU time recorded for the driver build")
    return total / 1e9


def measure(work, rounds):
    env = dict(os.environ, GOWORK="off", CGO_ENABLED="0", GOFLAGS="", GOCACHE=str(work / "seed"))
    for name in ("go.mod", "go.sum"):
        shutil.copyfile(ROOT / "tools/generate" / name, work / name)
    subprocess.run(["go", "mod", "edit", f"-require={DRIVER}@v0.0.0", f"-replace={DRIVER}={ROOT}"],
                   cwd=work, env=env, check=True)
    rows = subprocess.check_output(["go", "list", "-mod=mod", "-deps", "-f", "{{.ImportPath}}", STOCK, DRIVER],
                                   cwd=work, env=env, text=True).splitlines()
    cold = {p for p in rows if p in (STOCK, ENGINE, DRIVER) or p.startswith(DRIVER + "/")}
    warm = sorted(set(rows) - cold - {"unsafe", "C"})
    subprocess.run(["go", "build", *warm], cwd=work, env=env, check=True)
    samples = {STOCK: [], DRIVER: []}
    graph = work / "actions.json"
    for i in range(rounds):
        for name in list(samples)[::(-1)**i]:
            with tempfile.TemporaryDirectory(dir=work) as tmp:
                cache = Path(tmp) / "cache"
                shutil.copytree(work / "seed", cache)
                start = time.monotonic()
                subprocess.run(["go", "build", f"-debug-actiongraph={graph}", name],
                               cwd=work, env=dict(env, GOCACHE=str(cache)), check=True)
                wall = time.monotonic() - start
                actions = [a for a in json.loads(graph.read_bytes()) if a["Mode"] == "build" and a.get("Cmd")]
                expected = {STOCK, ENGINE} if name == STOCK else cold - {STOCK, ENGINE}
                actual = {a["Package"] for a in actions}
                if actual != expected:
                    raise ValueError(f"Unexpected compilation set for {name}: {actual ^ expected}")
                engine = [a for a in actions if a["Package"] != name]
                duration = (max(datetime.fromisoformat(a["TimeDone"]) for a in engine)
                            - min(datetime.fromisoformat(a["TimeStart"]) for a in engine))
                cpu = compilation_cpu_seconds(actions)
                samples[name].append((duration.total_seconds(), wall, cpu))
                print(name, "engine, wall, CPU (seconds)", samples[name][-1], flush=True)
    for key, values in samples.items():
        print(key, "medians", *(round(median(v), 4) for v in zip(*values)))
    return samples


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as temp:
        measure(Path(temp), int(os.environ.get("ROUNDS", "5")))
