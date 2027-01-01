# 1. Corriger ci.yml (scanner uniquement docs/ et passer les actions en v7)
cat << 'EOF' > .github/workflows/ci.yml
name: CI Solstice

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

permissions:
  contents: read

jobs:
  docs-check:
    name: Vérification Docs & Gouvernance
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Vérifier absence de wikilinks Obsidian dans docs/
        run: |
          if grep -rn '\[\[' docs/; then
            echo "Erreur : utiliser uniquement des liens Markdown standards dans docs/, pas de wikilinks."
            exit 1
          fi
      - name: Vérifier présence des fichiers clés
        run: |
          test -f AGENTS.md
          test -f CONTRIBUTING.md
          test -f docs/journal.md
          test -f docs/architecture.md
          test -f docs/cahier-des-charges.md

  go-backend:
    name: Backend Go (${{ matrix.os }})
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      matrix:
        os: [windows-latest, ubuntu-latest]
    steps:
      - uses: actions/checkout@v7
      - name: Vérifier si go.mod existe
        id: check_go
        shell: bash
        run: |
          if [ -f "go.mod" ]; then
            echo "exists=true" >> "$GITHUB_OUTPUT"
          else
            echo "exists=false" >> "$GITHUB_OUTPUT"
          fi
      - name: Setup Go
        if: steps.check_go.outputs.exists == 'true'
        uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
          cache: true
      - name: go vet
        if: steps.check_go.outputs.exists == 'true'
        run: go vet ./...
      - name: go test
        if: steps.check_go.outputs.exists == 'true'
        run: go test -race -v ./...
      - name: go build
        if: steps.check_go.outputs.exists == 'true'
        run: go build ./cmd/solstice

  web-frontend:
    name: Frontend TypeScript
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Vérifier si web/package.json existe
        id: check_web
        run: |
          if [ -f "web/package.json" ]; then
            echo "exists=true" >> "$GITHUB_OUTPUT"
          else
            echo "exists=false" >> "$GITHUB_OUTPUT"
          fi
      - name: Setup Node.js
        if: steps.check_web.outputs.exists == 'true'
        uses: actions/setup-node@v7
        with:
          node-version: 22
          cache: npm
          cache-dependency-path: web/package-lock.json
      - name: Install, Typecheck, Test & Build
        if: steps.check_web.outputs.exists == 'true'
        working-directory: web
        run: |
          npm ci
          npm run typecheck
          npm test
          npm run build
EOF

# 2. Mettre en attente gomod et npm dans dependabot.yml jusqu'à l'Issue #1 et le frontend
cat << 'EOF' > .github/dependabot.yml
version: 2
updates:
  - package-ecosystem: "github-actions"
    directory: "/"
    schedule:
      interval: "weekly"
  # À décommenter dès que go.mod existe (Issue #1) :
  # - package-ecosystem: "gomod"
  #   directory: "/"
  #   schedule:
  #     interval: "weekly"
  # À décommenter dès que web/package.json existe :
  # - package-ecosystem: "npm"
  #   directory: "/web"
  #   schedule:
  #     interval: "weekly"
EOF
