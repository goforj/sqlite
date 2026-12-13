"""Run the original driver's tests against a private copy of the verified engine."""
from pathlib import Path
import shutil
import subprocess


def run(root, stage, driver, engine):
    work = stage / "test"
    work.mkdir()
    for pattern in ("go.mod", "go.sum", "generated_*.go", "doc.go"):
        for src in root.glob(pattern):
            shutil.copyfile(src, work / src.name)
    shutil.copytree(root / "internal", work / "internal")
    for src in driver.glob("*.db"):
        shutil.copyfile(src, work / src.name)
    # Upstream white-box tests call private C entry points and register a VFS.
    # Link those helpers to this same engine, never to a second SQLite instance.
    for source, dest, pattern in (
        (driver, work, "*_test.go"),
        (engine / "vfs", work / "internal/vfs", "*.go"),
        (stage / "sqlite/lib", work / "internal/lib", "sqlite_*.go"),
        (stage / "sqlite/lib/bindings", work / "internal/lib/bindings", "sqlite_*.go"),
        (stage / "sqlite/lib/engine/sqlextra", work / "internal/engine/sqlextra", "*.go"),
    ):
        dest.mkdir(parents=True, exist_ok=True)
        for src in source.glob(pattern):
            if source != driver and src.name.endswith("_test.go"):
                continue
            text = (src.read_text().replace(' // import "modernc.org/sqlite"', '')
                    .replace('sql.Open("sqlite",', 'sql.Open(driverName,')
                    .replace('modernc.org/sqlite/lib', 'goforj.dev/sqlite/internal/lib')
                    .replace('modernc.org/sqlite/vfs', 'goforj.dev/sqlite/internal/vfs'))
            (dest / src.name).write_text(text)
    subprocess.run(["go", "test", "-mod=mod", "-count=1", "-timeout=10m", "-v", "."], cwd=work, check=True)


def engine_suite(stage, engine):
    """Check the original provenance, then run the engine tests on translated code."""
    work = stage / "modernc"
    # Module-cache directories are read-only. Create writable staging directories.
    for path in engine.rglob("*"):
        dest = work / path.relative_to(engine)
        if path.is_dir():
            dest.mkdir(parents=True, exist_ok=True)
        else:
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(path, dest)
    stamps = "^(TestVendorStamp|TestRepositoryStamp)$"
    base = ["go", "test", "-count=1", "-timeout=15m"]
    subprocess.run([*base, "-run", stamps, ".", "./internal/vendorstamp"], cwd=work, check=True)
    # The two stamp tests above hash the original source tree. All runtime tests
    # below must use the generated engine, including the private VFS and hooks.
    (work / "lib").rename(stage / "stock-lib")
    lib = stage / "sqlite/lib"
    for src in lib.rglob("*.go"):
        dest = work / "lib" / src.relative_to(lib)
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(src.read_bytes().replace(
            b"goforj.dev/sqlite/internal/engine", b"modernc.org/sqlite/lib/engine"))
    # The two long cancellation tests each take 200s. Isolate them so they
    # cannot hold a connection or global registrations across other tests.
    registered = "^TestRegisteredFunctions$"
    expiration = "/^(Query|Exec)Context_with_context_expiring$"
    jobs = [
        ["-skip", "^(TestVendorStamp|TestRepositoryStamp|TestRegisteredFunctions)$", "./..."],
        ["-run", registered, "-skip", registered + expiration, "."],
        *[["-run", registered + f"/^{op}Context_with_context_expiring$", "-v", "."]
          for op in ("Query", "Exec")],
    ]
    processes = [subprocess.Popen([*base, *args], cwd=work) for args in jobs]
    results = [proc.wait() for proc in processes]
    if any(results):
        raise RuntimeError(f"Engine suite failed with exit codes {results}")
