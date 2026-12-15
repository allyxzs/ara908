# ARA 908 — Semântica
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara908-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara908 demo

grafico:
	./bin/ara908 grafico assets/grafico.svg

serve:
	./bin/ara908 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara908 grafico /tmp/ara908-grafico-check.svg
	diff assets/grafico.svg /tmp/ara908-grafico-check.svg
	./bin/ara908 demo > /dev/null

clean:
	rm -f bin/.ara908-bin
