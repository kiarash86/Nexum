.PHONY: build test lint cover dist

build:
	go build -o bin/ ./...

test:
	go test -count=2 -shuffle=on -cover ./...

lint:
	@unformatted="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi
	go vet ./...
	go test -run '^TestPackageDependencies$$' ./internal

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

# Usage: make dist STUDENT_NUMBER=<number>
# Packs committed files only, so no .git folder, binaries or temporary files.
dist:
	@test -n "$(STUDENT_NUMBER)" || { echo "usage: make dist STUDENT_NUMBER=<number>"; exit 1; }
	git archive --format=zip -o "gitProject $(STUDENT_NUMBER).zip" HEAD
