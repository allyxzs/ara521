.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara521-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara521 demo

grafico:
	./bin/ara521 grafico assets/grafico.svg

serve:
	./bin/ara521 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara521 grafico /tmp/ara521-grafico-check.svg
	diff assets/grafico.svg /tmp/ara521-grafico-check.svg
	./bin/ara521 demo > /dev/null

clean:
	rm -f bin/.ara521-bin
