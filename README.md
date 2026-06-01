# 📻 Morse Trainer (`morse_trainer`)

A real-time, audio-visual Morse code training application built natively in Go. Designed for efficient learning and rhythm tracking, this local-first tool features automated high-fidelity sine-wave tone generation, interactive dual-mode exercises (Read & Write), and a dynamic offline word database cache.

---

## 🛠️ Features

- **Audio-Visual Synchronization**: Transmits audible frequencies ($700\\text{ Hz}$ sine waves) paired simultaneously with real-time on-screen visual timeline tracking (`.-.`) to reinforce muscular and auditory memory retention.
- **Smart Probability Distribution**: Configured for targeted character drills. Numbers are optimized to appear only $5\\%$ of the time during letter sessions, focusing $95\\%$ of your exposure on core alphabetical characters.
- **Dual Training Modalities**:
  - **Read Mode**: Listen to incoming audio/visual streams and translate them back into alphanumeric characters. Includes an extended 8-second structural review window on incorrect translations.
  - **Write Mode**: Key in Morse code using standard standard characters (`.` and `-`), validate alignment instantly against structural reference targets, and listen to a playback tracking loop.
- **Automated Lexicon Caching**: Automatically provisions a localized text file holding thousands of high-frequency words upon first launch, minimizing setup friction and providing seamless offline operation.

---

## 🏗️ Technical Architecture

The architecture relies entirely on native Go performance streams and standard IO channels to run without resource-heavy engine wrappers:

- **Audio Synthesis Engine**: Generates raw mathematical sine-wave buffers dynamically using sample rate transformations ($44100\\text{ Hz}$) channeled into a custom structural `BufferStreamer`.
- **Concurrency & Timing Control**: Employs Go's native timing mechanisms and blocking channel sequences (`chan struct{}`) to ensure visual on-screen character printouts align exactly with auditory signal durations.
- **State Machine Loop**: Orchestrates clean terminal screen resets (`\\033[H\\033[2J`), user console data entry pipelines via `bufio.Reader`, and dynamic mode selections.

---

## 🚀 System Requirements & Setup

### Prerequisites
Before compilation, ensure your local development machine contains:
1. **Go Toolchain**: Version 1.18 or newer ([Download here](https://go.dev/dl/)).
2. **Audio Drivers**: Ensure your terminal shell environment has direct access to standard PCM output lines (ALSA/PulseAudio on Linux, CoreAudio on macOS).

### Installation & Execution
1. Open your terminal, change directories into your project folder, and download module dependencies:

```

```text
Morse trainer README.md generated successfully.

```bash
   go mod tidy

```

2. Compile and run the application instantly:
```bash
go run .

```


3. To build a standalone native binary executable:
```bash
# Compile to a single local executable binary
go build -o morse_trainer

# Fire it up!
./morse_trainer

```



---

## ⌨️ Global Keybindings & Commands

* **`1 - 5`**: Main menu selections to route across specific exercise streams.
* **`exit` / `EXIT**`: Type into any translation text query box to abort your running tracking session and return safely to the primary dashboard menu.
* **`Spacebar`**: Use in **Write Mode** to explicitly separate unique code blocks (`.- .-- .`) for immediate matching.

---

## 🔒 Repository Integrity & Local Rules

To maintain a clean version tracking space, this repository implements a strict `.gitignore` layer designed to fully isolate temporary development artifacts, system caches, and local binaries:

```text
# Exclude native compilation output binaries
*.exe
*.test
*.out
morse_trainer

# Exclude editor swap files
.vscode/
.idea/
*.swp
*~
.DS_Store

```

