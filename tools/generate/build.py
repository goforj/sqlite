"""Build all supported targets from verified source in an empty directory."""
import argparse
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
TARGETS = ("darwin/arm64", "linux/amd64", "windows/amd64",
           "linux/arm64", "darwin/amd64", "windows/arm64")
TAGS = " || ".join("(" + t.replace("/", " && ") + ")" for t in TARGETS)
os.chdir(Path(__file__).resolve().parent)
os.environ.update(GOWORK="off", GOFLAGS="", CGO_ENABLED="0", ENGINE_TAGS=TAGS)


def module(name, checksum):
    info = subprocess.check_output(["go", "list", "-m", "-f", "{{.Sum}} {{.Dir}}", name], text=True)
    actual, path = info.strip().split(" ", 1)
    if actual != checksum:
        raise ValueError(f"Review changed module {name}")
    if name in ("modernc.org/libc", "modernc.org/sqlite"):
        selected = subprocess.check_output(["go", "list", "-m", "-f", "{{.Sum}}", name], cwd=ROOT, text=True)
        if selected.strip() != actual:
            raise ValueError(f"Root module and generator disagree on {name}")
    return Path(path)


def reduce_driver_allocations(raw):
    """Keep transient statements local and copy result text once before SQLite releases it."""
    def replace(old, new, count=1):
        nonlocal raw
        if raw.count(old) != count:
            raise ValueError(f"Review driver change near {old.splitlines()[0]}")
        raw = raw.replace(old, new)

    replace(r"""	b := make([]byte, len)
	copy(b, (*libc.RawMem)(unsafe.Pointer(p))[:len:len])
	return string(b), nil""", r"""	return string((*libc.RawMem)(unsafe.Pointer(p))[:len:len]), nil""")

    # Only the statement and tail output slots are reusable. Their values
    # point into separately owned SQLite and query storage.
    replace("beginMode       string", "beginMode       string\n\tprepareSlots    uintptr")
    replace("c.tls.Close()", """c.free(c.prepareSlots)
		c.prepareSlots = 0
		c.tls.Close()""")
    replace(r"""	var ppstmt, pptail uintptr

	defer func() {
		c.free(ppstmt)
		c.free(pptail)
	}()

	if ppstmt, err = c.malloc(int(ptrSize)); err != nil {
		return 0, err
	}

	if pptail, err = c.malloc(int(ptrSize)); err != nil {
		return 0, err
	}""", r"""	ppstmt := c.prepareSlots
	if ppstmt == 0 {
		ppstmt, err = c.malloc(2 * int(ptrSize))
		if err != nil {
			return 0, err
		}
	}
	// A nested prepare must not overwrite the caller's output slots.
	c.prepareSlots = 0
	defer func() {
		c.free(c.prepareSlots)
		c.prepareSlots = ppstmt
	}()
	pptail := ppstmt + ptrSize""")

    # Direct execution never publishes the temporary statement through
    # driver.Stmt. Only explicit Prepare needs a separately owned wrapper.
    replace("s, err := c.prepare(ctx, query)", """sqlText, err := libc.CString(query)
	s := stmt{c: c, psql: sqlText}""", 2)
    replace("return s.(*stmt).", "return s.", 2)
    replace("func (s *stmt) query(", "func (s stmt) query(")

    # Only a cancellable context shares the interrupt flag with a goroutine.
    replace("var done int32", "var done *int32", 2)
    replace("defer interruptOnDone(ctx, s.c, &done)()", """done = new(int32)
		defer interruptOnDone(ctx, s.c, done)()""", 2)
    replace("atomic.LoadInt32(&done) == 0", "(done == nil || atomic.LoadInt32(done) == 0)")
    replace("atomic.LoadInt32(&done) != 0", "done != nil && atomic.LoadInt32(done) != 0")
    return raw


def generate(stage):
    for command in (["mod", "download"], ["mod", "verify"], ["test", "./feather"],
                    ["build", "-o", stage / "transform", "./feather"]):
        subprocess.run(["go", *command], check=True)
    driver = module("github.com/glebarez/go-sqlite", "h1:FyhIq4jqmgphQAUlY79zPldYGwISEZikaDfhiGWkkaI=")
    engine = module("modernc.org/sqlite", "h1:ClxazqRFNfr7XPHTVLbyzTVz2PjWPz+BfJNu2e8JDMs=")
    module("modernc.org/libc", "h1:ejn7HtTV3GknNKbklqWQ1nvUrfX8mTxs1D+xp/JQwy4=")
    out = stage / "driver"
    out.mkdir()
    for src in driver.glob("*.go"):
        if src.name.endswith("_test.go") or src.name == "addport.go":
            continue
        raw = src.read_text()
        if src.name == "sqlite.go":
            raw = reduce_driver_allocations(raw)
            raw = f"//go:build !({TAGS})\n\n" + raw.replace('"modernc.org/sqlite/lib"', '"goforj.dev/sqlite/internal/abi"')
        (out / src.name).write_text(raw)
    for target in TARGETS:
        system, arch = target.split("/")
        print("Generating", target, flush=True)
        subprocess.run([stage / "transform", stage / "sqlite/lib"], check=True,
                       env=dict(os.environ, GOOS=system, GOARCH=arch))
    files = {}
    for src in out.rglob("*.go"):
        raw = src.read_text().replace(' // import "modernc.org/sqlite"', '')
        raw = raw.replace('//go:generate go run generator.go -full-path-comments\n\n', '')
        if src.name == "sqlite.go" or src.name.startswith("calls_sqlite_"):
            old = 'driverName              = "sqlite"'
            if raw.count(old) != 1 or raw.count("sql.Register(driverName,") != 1:
                raise ValueError("Review driver registration")
            raw = raw.replace(old, "driverName              = DriverName")
        if "// Code generated" not in raw:
            raw = "// Code generated from github.com/glebarez/go-sqlite v1.23.0. DO NOT EDIT.\n\n" + raw
        name = src.relative_to(out)
        if name.parent == Path("."):
            name = Path("generated_" + name.name)
        files[name] = subprocess.run(["gofmt"], input=raw.encode(), check=True, stdout=subprocess.PIPE).stdout
    for src in (stage / "sqlite/lib/engine").glob("*/*.go"):
        if src.parent.name != "sqlextra":
            files[Path("internal/engine") / src.parent.name / src.name] = src.read_bytes()
    files[Path("LICENSE")] = (driver / "LICENSE").read_bytes()
    for base, names in [(driver, ["AUTHORS", "CONTRIBUTORS", "SQLITE-LICENSE"]),
                        (engine, ["LICENSE", "LICENSE-SQLITE", "LICENSE-SQLITE_VEC", "LICENSE-3RD-PARTY.md", "AUTHORS", "CONTRIBUTORS"])]:
        for name in names:
            files[Path("licenses") / base.name.split("@")[0] / name] = (base / name).read_bytes()
    return files, driver, engine


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--upstream", action="store_true")
    args = parser.parse_args()
    if args.upstream:
        args.check = True
    with tempfile.TemporaryDirectory() as stage:
        files, driver, engine = generate(Path(stage))
        verify(files, args.check)
        if args.upstream:
            import upstream
            upstream.engine_suite(Path(stage), engine)
            upstream.run(ROOT, Path(stage), driver, engine)


def verify(files, check):
    existing = {p.relative_to(ROOT) for pattern in ("generated_*.go", "internal/engine/*/*.go", "internal/abi/*.go", "licenses/*/*")
                for p in ROOT.glob(pattern)}
    stale = existing - files.keys()
    if stale:
        raise SystemExit(f"Review obsolete files before removing them: {sorted(stale)}")
    changed = [p for p, data in files.items() if not (ROOT / p).exists() or (ROOT / p).read_bytes() != data]
    if check and changed:
        raise SystemExit(f"Generated files differ: {changed}")
    for p in changed:
        (ROOT / p).parent.mkdir(parents=True, exist_ok=True)
        (ROOT / p).write_bytes(files[p])
    print(f"{len(files)} files verified, {len(changed)} updated")


if __name__ == "__main__":
    main()
