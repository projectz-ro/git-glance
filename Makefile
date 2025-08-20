PROJECT := git-glance
SRC_DIR := ./cmd
BIN_DIR := /usr/local/bin

.PHONY: all build clean install run

all: clean build

build: $(SRC)
	go build -o $(PROJECT) $(SRC_DIR) 

clean: 
	rm -f $(PROJECT)

install: clean build
	sudo mv $(PROJECT) $(BIN_DIR)/

run: build
	./$(PROJECT)

