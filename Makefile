.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1616-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1616 demo
grafico:
	./bin/ara1616 grafico assets/grafico.svg
serve:
	./bin/ara1616 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1616 grafico /tmp/ara1616-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1616-grafico-check.svg
	./bin/ara1616 demo > /dev/null
	./bin/ara1616 calculate exemplo/input.json > /dev/null
clean:
	rm -f bin/.ara1616-bin
