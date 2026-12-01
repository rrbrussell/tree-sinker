.PHONY: clean clean_cache

GO_BINARY := $(shell which go)
GO_BUILD := $(GO_BINARY) build -o target/

prefix = /usr/local
datarootdir = $(prefix)/share
datadir = $(datarootdir)
exec_prefix = $(prefix)
bindir = $(exec_prefix)/bin
mandir = $(datarootdir)/man
man1dir = $(mandir)/man1
docdir = $(datarootdir)/doc/tree-sinker
sysconfdir = $(prefix)/etc
libdir = $(exec_prefix)/lib

clean: clean_cache
	rm --force --recursive target

clean_cache:
	$(GO_BINARY) clean -cache

target/.keep:
	mkdir target
	touch target/.keep

build: target/.keep $(GO_FILES)
	$(GO_BUILD) -v ./...
