"""Check file interchange, then benchmark stock and generated drivers separately."""
import argparse
import os
from pathlib import Path
import re
from statistics import median
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
os.environ.update(GOWORK="off", CGO_ENABLED="0", GOFLAGS="")


def run(work, *args, **env):
    return subprocess.check_output(args, cwd=work, env=dict(os.environ, **env), text=True)


def shared_tests(root):
    """Only external-package tests can run unchanged against both drivers."""
    for path in root.glob("*_test.go"):
        if re.search(r"^package sqlite_test$", path.read_text(), re.M):
            yield path


def build(work):
    for name in ("go.mod", "go.sum"):
        (work / name).write_bytes((ROOT / "tools/generate" / name).read_bytes())
    run(work, "go", "mod", "edit", "-require=goforj.dev/sqlite@v0.0.0",
        f"-replace=goforj.dev/sqlite={ROOT}")
    fixtures = ROOT / "tools/generate/testdata"
    (work / "coexist_test.go").write_bytes((fixtures / "coexist_test.go").read_bytes())
    subprocess.run(["go", "test", "-mod=mod", "-count=1", "."], cwd=work, check=True)
    for variant in ("stock", "generated"):
        source = work / variant
        source.mkdir()
        for path in [*shared_tests(ROOT), fixtures / "handoff_test.go", fixtures / "cpu_test.go"]:
            raw = path.read_text().replace("package sqlite_test", "package comparison")
            raw = raw.replace("b.ReportAllocs()", "b.ReportAllocs(); defer reportCPU(b, processCPU(b))")
            if variant == "stock":
                raw = raw.replace('"goforj.dev/sqlite"', '_ "github.com/glebarez/go-sqlite"')
                raw = raw.replace("sqlite.DriverName", '"sqlite"')
            (source / path.name).write_text(raw)
        run(work, "go", "test", "-mod=mod", "-c", "-o", f"{variant}.test", "./"+variant)
        subprocess.run([work / f"{variant}.test"], cwd=work, check=True)
    for first, second in (("stock", "generated"), ("generated", "stock")):
        for n, name in enumerate((first, second, first)):
            run(work, work / f"{name}.test", "-test.run=^TestEngineHandoff$",
                SQLITE_HANDOFF_PATH=str(work / f"{first}.db"), SQLITE_HANDOFF_COUNT=str(n * 256))
    print("Both drivers reopened, extended and verified each other's databases.", flush=True)


def benchmarks(work, variant, pattern, duration):
    output = run(work, work / f"{variant}.test", "-test.run=^$", "-test.bench=" + pattern,
                 "-test.benchmem", "-test.benchtime=" + duration, GOMAXPROCS="1")
    data = re.findall(r"^(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) cpu-ns/op\s+(\d+) B/op\s+(\d+) allocs/op", output, re.M)
    if not data:
        raise ValueError(output)
    return {name: (float(wall), float(cpu), int(allocs)) for name, wall, cpu, _, allocs in data}


def measure(work, rounds, benchmark):
    # Pair each query immediately so unrelated builds affect both drivers similarly.
    names = benchmarks(work, "stock", benchmark, "1x")
    if names.keys() != benchmarks(work, "generated", benchmark, "1x").keys():
        raise ValueError("Driver benchmark sets differ")
    samples = {name: {"stock": [], "generated": []} for name in names}
    for i in range(rounds):
        # Spread each workload over the entire run to avoid measuring a single
        # burst of background activity for one query.
        for name, pair in samples.items():
            pattern = "/".join("^" + re.escape(part) + "$" for part in name.split("/"))
            for variant in list(pair)[::(-1)**i]:
                row = benchmarks(work, variant, pattern, "150ms")
                if row.keys() != {name}:
                    raise ValueError(f"Unexpected workloads for {name}: {row.keys()}")
                pair[variant].append(row[name])
        print(f"Completed benchmark pair {i+1}/{rounds}", flush=True)
    print("Workload                         stock ns/op   generated ns/op  paired wall   paired CPU    allocs/op")
    for name, pair in samples.items():
        stock, generated = [median(v[0] for v in items) for items in pair.values()]
        allocs = [median(v[2] for v in items) for items in pair.values()]
        wall, cpu = [median(b[k] / a[k] for a, b in zip(*pair.values(), strict=True)) - 1 for k in (0, 1)]
        print(f"{name:32} {stock:10.1f} {generated:16.1f} {wall:+11.1%} {cpu:+12.1%}    {allocs[0]} -> {allocs[1]}", flush=True)
    return samples


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=0)
    parser.add_argument("--bench", default=".")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        build(Path(tmp))
        if args.rounds:
            measure(Path(tmp), args.rounds, args.bench)
