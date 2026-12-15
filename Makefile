.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara731-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara731 demo

grafico:
	./bin/ara731 grafico assets/grafico.svg

serve:
	./bin/ara731 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara731 grafico /tmp/ara731-grafico-check.svg
	diff assets/grafico.svg /tmp/ara731-grafico-check.svg
	./bin/ara731 demo > /dev/null

clean:
	rm -f bin/.ara731-bin
