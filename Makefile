.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1528-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1528 demo
grafico:
	./bin/ara1528 grafico assets/grafico.svg
serve:
	./bin/ara1528 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1528 grafico /tmp/ara1528-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1528-grafico-check.svg
	./bin/ara1528 demo > /dev/null
	./bin/ara1528 checklist exemplo/testamento.json > /dev/null
clean:
	rm -f bin/.ara1528-bin
