.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara440 demo

grafico:
	./bin/ara440 grafico

serve:
	./bin/ara440 serve
