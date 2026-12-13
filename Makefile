export GOWORK := off
export CGO_ENABLED := 0

.PHONY: generate check test verify benchmark performance

generate:
	python3 tools/generate/build.py
	python3 tools/gorm.py

check:
	python3 tools/generate/build.py --check
	python3 tools/gorm.py --check

test:
	go test -count=1 ./...
	python3 tools/vet.py
	python3 -m unittest discover -s tools -p "*_test.py"
	cd tools/generate && go test -count=1 ./... && go vet ./...

verify: test
	python3 tools/generate/build.py --upstream
	python3 tools/gorm.py --check
	python3 tools/compare.py
	bash tools/platforms.sh
	bash tools/consumer.sh

benchmark:
	python3 tools/compile.py
	python3 tools/compare.py --rounds 10

performance:
	python3 tools/performance.py
