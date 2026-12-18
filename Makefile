.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1968-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1968 demo
grafico:
	./bin/ara1968 grafico assets/grafico.svg
serve:
	./bin/ara1968 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1968 grafico /tmp/ara1968-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1968-grafico-check.svg
	./bin/ara1968 demo > /dev/null
	./bin/ara1968 mezze exemplo/mezze.json > /dev/null
clean:
	rm -f bin/.ara1968-bin
