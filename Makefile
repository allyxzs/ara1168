.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1168-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1168 demo
grafico:
	./bin/ara1168 grafico assets/grafico.svg
serve:
	./bin/ara1168 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1168 grafico /tmp/ara1168-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1168-grafico-check.svg
	./bin/ara1168 demo > /dev/null
	./bin/ara1168 plan exemplo/semana.json > /dev/null
clean:
	rm -f bin/.ara1168-bin
