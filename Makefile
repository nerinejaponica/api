.PHONY: test cover cover-html check mocks install-tools

COVER_FILE := coverage.out
# mockgen LIVES IN GOPATH/bin, WHICH IS NOT ALWAYS ON PATH
MOCKGEN := $(shell go env GOPATH)/bin/mockgen
# SAME FOR gotestsum
GOTESTSUM := $(shell go env GOPATH)/bin/gotestsum
# testname: ONE LINE PER TEST. CI OVERRIDES IT WITH github-actions FOR GROUPS AND ANNOTATIONS
TEST_FORMAT ?= testname

# RUN ALL TESTS
test:
	go test ./... -count=1

# RUN TESTS AND PRINT ONE COVERAGE TABLE FOR ALL OF internal/
cover:
	@go test ./test/... -count=1 -coverpkg=./internal/... -coverprofile=$(COVER_FILE) > /dev/null
	@scripts/coverage-table.sh $(COVER_FILE)

# OPEN HTML COVERAGE REPORT IN BROWSER
cover-html: cover
	go tool cover -html=$(COVER_FILE)

# SAME CHECKS AS CI WILL RUN
check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)
	go vet ./...
	$(GOTESTSUM) --format $(TEST_FORMAT) -- ./... -count=1

# INSTALL DEV TOOLS, PINNED TO A COMMIT HASH
install-tools:
	go install go.uber.org/mock/mockgen@2d1c58167e30f380cf78e44a43b100a14767e817 # v0.6.0
	go install gotest.tools/gotestsum@c4a0df2e75a225d979a444342dd3db752b53619f # v1.13.0

# GENERATE MOCKS FOR TESTS, COMMIT THE RESULT SO CI DOES NOT NEED mockgen
mocks:
	$(MOCKGEN) -source=internal/db/querier.go -destination=test/mock/querier_mock.go -package=mock
