SVG_ICON := public/favicon.svg

.PHONY: deps
deps:
	npm ci
	npm install --no-save @vite-pwa/assets-generator

.PHONY: favicon
favicon: $(SVG_ICON)
	npx --yes @vite-pwa/assets-generator --preset minimal $(SVG_ICON)

.PHONY: build
build:
	npm run build && touch ../internal/webui/dist/.gitkeep