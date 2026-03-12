# ansible-query
VERSION ?= v1.0.0
# Default to user-space installs (no sudo required)
PREFIX  ?= $(HOME)/.local
SCRIPT  := ./scripts

.PHONY: build test package install install-system uninstall uninstall-system clean

build:
	VERSION=$(VERSION) $(SCRIPT)/build.sh

test:
	$(SCRIPT)/test.sh --race --cover

package: build
	VERSION=$(VERSION) $(SCRIPT)/package.sh

install: build
	PREFIX=$(PREFIX) $(SCRIPT)/install.sh --prefix $(PREFIX)

uninstall:
	PREFIX=$(PREFIX) $(SCRIPT)/uninstall.sh --prefix $(PREFIX)

install-system: build
	sudo env "PATH=$(PATH)" PREFIX=/usr/local $(SCRIPT)/install.sh --prefix /usr/local

uninstall-system:
	sudo PREFIX=/usr/local $(SCRIPT)/uninstall.sh --prefix /usr/local

clean:
	$(SCRIPT)/clean.sh
