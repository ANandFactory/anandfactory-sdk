REPO := ANandFactory/anandfactory-sdk

.PHONY: check test vet fmt tag release mirror help

help: ## Show this help
	@grep -E '^[a-z].*:.*##' $(MAKEFILE_LIST) | sort | awk -F ':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

check: vet test ## Vet + test all packages

vet: ## Run go vet on all packages
	go vet ./...
	cd device && go vet ./...
	cd stream && go vet ./...

test: ## Run tests on all packages
	go test ./...
	cd device && go test ./...
	cd stream && go test ./...

fmt: ## Format all Go files
	gofmt -w *.go device/*.go stream/*.go

tag: ## Tag a new version (usage: make tag V=v0.2.0)
	@test -n "$(V)" || (echo "usage: make tag V=v0.2.0" && exit 1)
	git tag $(V)
	git push origin $(V)
	@echo "tagged $(V)"

mirror: ## Push to GitHub mirror
	git push github --all
	git push github --tags
	@echo "✓ Mirrored to github.com/ANandFactory/anandfactory-sdk"

release: check tag ## Check + tag + GitHub Release (usage: make release V=v0.2.0)
	@TOKEN=$$(grep 'anandfactory-sdk' ~/.git-credentials-beastoin | sed 's|https://[^:]*:\([^@]*\)@.*|\1|') && \
	curl -sf -X POST \
	  -H "Authorization: Bearer $$TOKEN" \
	  -H "Accept: application/vnd.github+json" \
	  "https://api.github.com/repos/$(REPO)/releases" \
	  -d '{"tag_name":"$(V)","name":"$(V)","body":"Go SDK release $(V).\n\n## Install\n```\ngo get anandfactory/sdk@$(V)\n```","draft":false,"prerelease":false}' \
	  > /dev/null && \
	echo "released $(V) → https://github.com/$(REPO)/releases/tag/$(V)"
