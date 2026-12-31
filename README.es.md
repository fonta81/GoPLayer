# GoPlayer

[Leer en inglés](README.md)

> Un reproductor de música TUI (Interfaz de Usuario de Terminal) completo, escrito en Go y potenciado por **Bubble Tea**, **Lipgloss** y **Beep**.

GoPlayer ofrece una experiencia de reproducción de audio moderna y elegante directamente en tu terminal. Construido siguiendo **The Elm Architecture** (Model-View-Update), proporciona una navegación fluida, exploración dinámica de directorios, controles de volumen, modos de reproducción personalizables y un estilo visual inspirado en Catppuccin Mocha.

---

## Características Principales

- **Interfaz de Usuario de Terminal (TUI)**: Interfaz elegante y responsiva con indicadores de estado, barras de progreso, controles de pista y un menú principal interactivo para todas las acciones.
- **Biblioteca Musical y Explorador de Directorios**: Selector visual (`o` / `Ctrl+O`) para explorar subcarpetas y cambiar el directorio de música sobre la marcha (restringido a `$HOME`). Escanea automáticamente `./music`, `./songs`, `~/Music`, `~/Música`, la configuración guardada o un flag `-dir` personalizado.
- **Configuración Persistente**: Recuerda la última carpeta de música seleccionada y los ajustes del ecualizador en `~/.config/goplayer/config.json`.
- **Soporte para Múltiples Formatos**: Reproduce **MP3**, **WAV**, **FLAC**, **OGG** (Vorbis y Opus) y **Opus** (`.opus`).
- **Reproducción y Control de Audio**: Play/pausa, siguiente/anterior, búsqueda en la pista y control de volumen preciso con escala logarítmica, limitador y silenciado instantáneo.
- **Lista de Reproducción y Metadatos**: Cola interactiva con pistas actuales, futuras y anteriores, eliminación de pistas y extracción automática de metadatos de **Título**, **Artista** y **Álbum**.
- **Filtro Rápido (Quick Filter)**: `Ctrl+F` abre una búsqueda en línea (fuzzy/substring) que filtra la lista por Título o Artista en tiempo real.
- **Ecualizador de 5 Bandas**: EQ paramétrico con biquads (60Hz, 250Hz, 1kHz, 4kHz, 10kHz, ±12 dB por banda) con bypass y ajustes persistentes (`e`).
- **Modos de Reproducción**: **Aleatorio (Shuffle)** y **Repetición** desactivada / una / todo.

---

## Estructura del Proyecto

```text
.
├── cmd
│   └── goplayer
│       └── main.go             # Punto de entrada
├── internal
│   └── player
│       ├── audio               # Motor de reproducción y controles (Beep)
│       ├── config              # Gestión de configuración persistente
│       ├── eq                  # Ecualizador de cinco bandas
│       ├── format              # Utilidades de formatos de audio
│       ├── library             # Escaneo de directorios y extracción de metadatos
│       ├── model               # Pistas, listas y estado de reproducción
│       └── tui                 # Modelos, entrada, actualizaciones y vistas de Bubble Tea
├── menu                        # Modelo y pruebas TUI del menú principal
├── test_music                  # Archivos de audio pequeños para pruebas
├── .goreleaser.yml             # Configuración de compilación y publicación
├── flake.nix             # Flake para entorno de desarrollo en Nix
└── flake.lock
```

---

## Stack Tecnológico y Arquitectura

- **Lenguaje**: [Go (Golang)](https://golang.org/)
- **Arquitectura**: The Elm Architecture / Model-View-Update (MVU)
- **Frameworks y Librerías**:
  - [Charm Bubble Tea](https://github.com/charmbracelet/bubbletea) — Framework TUI basado en Elm.
  - [Charm Lipgloss](https://github.com/charmbracelet/lipgloss) — Definiciones de estilo y diseños de terminal.
  - [Charm Bubbles Progress & TextInput](https://github.com/charmbracelet/bubbles) — Componentes de barra de progreso y campo de texto.
  - [Faiface Beep](https://github.com/faiface/beep) — Librería de audio para Go (decodificación, remuestreo, control de volumen y reproducción).
- **Entorno de desarrollo**: [Nix Flakes](https://nixos.wiki/wiki/Flakes) (suministra Go, gopls, pkg-config, alsa-lib).

---

## Prerrequisitos

Antes de ejecutar GoPlayer, asegúrate de tener instalado en tu sistema:

- **Go** (versión 1.27 o superior, según `go.mod`)
- Librerías de desarrollo de audio del sistema (ej. `alsa-lib` / `pkg-config` en Linux si se compila con soporte de audio CGO). Como alternativa, puedes usar **Nix**.

---

## Instalación y Configuración

### Configuración Estándar

1. **Clona el repositorio**:
   ```bash
   git clone https://github.com/fonta81/GoPLayer.git
   cd GoPLayer
   ```

2. **Instala las dependencias de Go**:
   ```bash
   go mod tidy
   ```

3. **Ejecuta la aplicación**:
   ```bash
   go run ./cmd/goplayer
   ```

### Usando Nix Flake

Si utilizas Nix con soporte para flakes habilitado:

```bash
nix develop
go run ./cmd/goplayer
```

---

## Uso

### Ejecución Predeterminada
Al iniciar, GoPlayer muestra el menú principal y busca música en `./music`, `./songs`, la carpeta de música predeterminada del sistema o la guardada en `~/.config/goplayer/config.json`:

```bash
go run ./cmd/goplayer
```

### Especificar un Directorio de Música Personalizado
Pasa el flag `-dir` para apuntar a una carpeta específica al iniciar:

```bash
go run ./cmd/goplayer -dir /ruta/a/tu/musica
```

---

## Atajos de Teclado y Controles

### Menú Principal
| Tecla | Acción |
| :--- | :--- |
| `↑` / `k` | Mover selección hacia arriba |
| `↓` / `j` | Mover selección hacia abajo |
| `Enter` / `Space` | Seleccionar opción del menú |
| `1`–`7` | Seleccionar una opción directamente |
| `p` / `Esc` | Abrir la vista completa del reproductor |
| `q` / `Ctrl+C` | Salir |

### Pantalla de Reproducción
| Tecla | Acción |
| :--- | :--- |
| `Space` | Alternar Play / Pausa |
| `n` | Pista siguiente |
| `N` | Pista anterior (o reiniciar la pista actual si el tiempo transcurrido > 3s) |
| `.` o `>` | Adelantar (10 segundos) |
| `,` o `<` | Atrasar (10 segundos) |
| `0` | Reiniciar pista actual |

### Navegación y Cola
| Tecla | Acción |
| :--- | :--- |
| `↑` / `k` | Mover cursor de selección hacia arriba |
| `↓` / `j` | Mover cursor de selección hacia abajo |
| `Enter` | Reproducir pista seleccionada |
| `d` | Eliminar pista seleccionada de la cola |
| `l` | Alternar visibilidad del panel de cola |
| `o` / `Ctrl+O` | Abrir explorador visual de directorios |
| `Ctrl+F` | Abrir filtro rápido (buscar Título o Artista) |
| `Esc` | Volver al Menú Principal (cuando no se está en el filtro ni en el explorador) |

### Audio y Modos
| Tecla | Acción |
| :--- | :--- |
| `+` / `=` | Subir volumen |
| `-` | Bajar volumen |
| `m` | Alternar Mute |
| `s` | Alternar modo Aleatorio |
| `r` | Ciclar modo de Repetición (Desactivado → Una → Todo) |
| `e` | Abrir/cerrar panel del Ecualizador |

#### Panel del Ecualizador (con `e` activo)
| Tecla | Acción |
| :--- | :--- |
| `←` / `→` (o `h`/`l`) | Seleccionar banda |
| `↑` / `↓` (o `k`/`j`) | Ajustar ganancia ±1 dB |
| `0` | Resetear banda seleccionada |
| `x` | Activar/desactivar EQ (bypass) |
| `Esc` / `e` | Cerrar panel y guardar ajustes |

### Explorador de Directorios (Modo Activo)
| Tecla | Acción |
| :--- | :--- |
| `↑` / `k` | Mover cursor hacia arriba |
| `↓` / `j` | Mover cursor hacia abajo |
| `←` / `Backspace` | Navegar al directorio padre (dentro de `$HOME`) |
| `→` / `Enter` | Entrar al directorio seleccionado |
| `Space` | Confirmar y escanear el directorio seleccionado |
| `Esc` / `q` | Cancelar selección de directorio |

### Filtro Rápido (Modo Activo)
| Tecla | Acción |
| :--- | :--- |
| `↑` / `k` | Mover selección en sugerencias / coincidencias |
| `↓` / `j` | Mover selección en sugerencias / coincidencias |
| `Enter` | Reproducir pista coincidente seleccionada y cerrar filtro |
| `Esc` | Cancelar y cerrar filtro |

### Sistema
| Key | Action |
| :--- | :--- |
| `h` o `?` | Alternar visibilidad del panel de ayuda |
| `q` o `Ctrl+C` | Salir de GoPlayer |

---

## Licencia

Este proyecto está bajo la [Licencia MIT](LICENSE).
