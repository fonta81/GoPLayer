# Pendientes — README

## Errores claros

- [ ] **Tema visual mal atribuido** — `README.md:7` / `README.es.md:7`: dice "Dracula-themed / inspirado en Dracula", pero la paleta real es **Catppuccin Mocha** (`#F5C2E7`, `#94E2D5`, `#A6E3A1`…; ver `menu/menu_view.go:10` y `internal/player/tui/theme.go`).
- [ ] **`Esc` para volver al menú principal** — `README.md:153` / `README.es.md:153`: dice "when not in filter or directory browser / cuando no se está en el filtro ni en el explorador", pero también queda desactivado cuando el **ecualizador está abierto** (`internal/player/tui/root.go`, condición `!equalizer.Active`).

## Errores menores / de precisión

- [ ] **Tabla "Sistema" sin traducir en `README.es.md:193`**: encabezado `| Key | Action |` (debería ser `| Tecla | Acción |`).
- [ ] **"Carpeta de música predeterminada del sistema"** — `README.md:106` / `README.es.md:106`: el código no consulta el directorio del sistema/XDG; añade `~/Music` y `~/Música` a `./music` y `./songs` (`internal/player/tui/commands.go:21-31`, `internal/player/library/scan.go`).
- [ ] **Ruta de configuración fija** — `README.md:15` / `README.es.md:15`: dice `~/.config/goplayer/config.json`, pero usa `os.UserConfigDir()` (`internal/player/config/config.go:22`). En Linux coincide; en macOS/Windows sería otra ruta, y el proyecto compila para Windows (`.goreleaser.yml`).
- [ ] **Estructura del proyecto desactualizada/incompleta** — bloque del árbol en ambos README:
  - Faltan `docs/`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `.github/`, `go.mod`/`go.sum`.
  - `flake.nix` aparece desalineado en el árbol.
  - `internal/player/format` se describe como "Audio format helpers", pero contiene helpers de duración/truncado/porcentaje de volumen, no de formatos de audio.
- [ ] **Inconsistencia de versión de Go entre documentos** (no es error del README en sí):
  - README y `go.mod` dicen **Go 1.27**; `CONTRIBUTING.md` dice **Go 1.26.5 or newer, matching go.mod**.
  - A diciembre de 2026, 1.27 aún no existiría (saldría en feb. 2027); probablemente `go.mod`/README son los que están mal.
