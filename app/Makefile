.PHONY: test-unit
test-unit:
	go test ./... -v

.PHONY: overflow
overflow:
	go run ./cmd/app -mode=step -n=5 -a=2 -b=2 -devices=1 -buffer=2