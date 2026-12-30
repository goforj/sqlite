"""Compare the two drivers on the same host before accepting a release."""
from pathlib import Path
from statistics import median
import tempfile

import compare
import compile as builds


def regressions(compilation, runtime):
    """Report lost build savings, runtime slowdowns and additional allocations."""
    errors = []
    for index, label in enumerate(("engine", "driver")):
        stock = median(row[index] for row in compilation[builds.STOCK])
        generated = median(row[index] for row in compilation[builds.DRIVER])
        if generated > stock * 0.75:
            errors.append(f"{label} saved less than 25% of build time")
    if len(runtime) < 15 or "BenchmarkSQLiteReturning" not in runtime:
        errors.append("missing runtime workloads")
    for name, pair in runtime.items():
        stock, generated = pair["stock"], pair["generated"]
        for k, metric in enumerate(("elapsed time", "CPU time")):
            ratios = [b[k] / a[k] for a, b in zip(stock, generated, strict=True)]
            if median(ratios) > 1.05 or sum(r > 1.02 for r in ratios) >= 0.9 * len(ratios):
                errors.append(f"{name} {metric} changed by {median(ratios)-1:+.1%}")
        if median(row[2] for row in generated) > median(row[2] for row in stock):
            errors.append(f"{name} allocated more objects")
    return errors


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        compilation = builds.measure(Path(tmp), 5)
    with tempfile.TemporaryDirectory() as tmp:
        compare.build(Path(tmp))
        runtime = compare.measure(Path(tmp), 20, ".")
    errors = regressions(compilation, runtime)
    if errors:
        raise SystemExit("\n".join(errors))
