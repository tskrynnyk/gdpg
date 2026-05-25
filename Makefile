SRC := gdpg.go
BIN := gdpg

$(BIN): $(SRC) go.sum
	go build $<

$(SRC):

go.sum: go.mod
	go mod tidy
	#go mod download

install: $(BIN)
	install -m 0755 $< ~/bin

clean:
	go clean
	rm -f $(BIN)

.PHONY: install clean

