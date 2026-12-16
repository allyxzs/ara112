.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara112-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara112 demo

grafico:
	./bin/ara112 grafico assets/grafico.svg

serve:
	./bin/ara112 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara112 grafico /tmp/ara112-grafico-check.svg
	diff assets/grafico.svg /tmp/ara112-grafico-check.svg
	./bin/ara112 demo > /dev/null
	./bin/ara112 diagnosticar exemplo/erro.json > /dev/null
	./bin/ara112 bisseccao 128 > /dev/null

clean:
	rm -f bin/.ara112-bin
