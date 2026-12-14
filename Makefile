.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara413 demo

grafico:
	./bin/ara413 grafico

serve:
	./bin/ara413 serve
