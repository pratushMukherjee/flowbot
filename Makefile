.PHONY: build test run seed clean

build:
	go build -o flowbot.exe .

test:
	go test ./... -v -count=1

run: build
	./flowbot.exe

seed: build
	./flowbot.exe fetch --ticker AAPL --days 10
	./flowbot.exe fetch --ticker MSFT --days 10

clean:
	rm -f flowbot.exe *.db
