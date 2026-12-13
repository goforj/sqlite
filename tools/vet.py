"""Keep vet checks enabled on handwritten code and scope exceptions to translated files."""
import json
from pathlib import Path
import subprocess
import sys

root = Path(__file__).resolve().parents[1]
result = subprocess.run(["go", "vet", "-json", "./..."], cwd=root, capture_output=True, text=True)
# Older Go versions write JSON to stderr and prefix packages with # headers.
output = "\n".join(line for line in (result.stdout + "\n" + result.stderr).splitlines()
                   if not line.startswith("# ")).strip()
errors = []
while output:
    report, end = json.JSONDecoder().raw_decode(output)
    output = output[end:].lstrip()
    for package, checks in report.items():
        for check, findings in checks.items():
            for finding in findings:
                path = Path(finding["posn"].rsplit(":", 2)[0]).resolve().relative_to(root)
                if path.match("internal/engine/*/sqlite_*.go") and check in ("unreachable", "assign", "unsafeptr"):
                    continue
                if path.parent == Path(".") and path.match("generated_*.go") and check == "unsafeptr":
                    continue
                errors.append(f"{finding['posn']}: {finding['message']}")
if errors:
    sys.exit("\n".join(errors))
result.check_returncode()
