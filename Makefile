.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1520-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1520 demo
grafico:
	./bin/ara1520 grafico assets/grafico.svg
serve:
	./bin/ara1520 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1520 grafico /tmp/ara1520-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1520-grafico-check.svg
	./bin/ara1520 demo > /dev/null
	./bin/ara1520 minutes exemplo/ata.json > /dev/null
clean:
	rm -f bin/.ara1520-bin
