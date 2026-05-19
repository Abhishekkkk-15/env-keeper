# Env Keeper CLI

`env-keeper` is a secure, command-line utility written in Go using Cobra for managing environment variables across multiple workspaces (projects) and environments (stages). It protects your credentials at rest using authenticated cryptography and enables backing up the encrypted store using Git.

## Key Features

- **AES-GCM Authenticated Encryption**: Values are individually encrypted at rest.
- **PBKDF2 Key Derivation**: Encryption keys are derived using PBKDF2 with SHA-256 and a cryptographically random salt.
- **Multi-Workspace Isolation**: Keep credentials separated by projects (e.g. `default`, `website`, `nexus`).
- **Target Environments**: Switch environments inside a workspace (e.g. `dev`, `staging`, `prod`).
- **Git-Based Remote Syncing**: Safely backup and share your encrypted store via a remote Git repository.
- **Shell Export Integration**: Inject variables directly into your current shell session.

---

## Installation & Setup

### Prerequisites
- [Go](https://go.dev/doc/install) 1.20+
- [Git](https://git-scm.com/downloads) (optional, required for sync functionality)

### Quick One-Click Installation (Recommended)

#### macOS & Linux
Install instantly via terminal:
```bash
curl -fsSL https://raw.githubusercontent.com/Abhishekkkk-15/env-keeper/main/install.sh | sh
```

#### Windows (PowerShell)
Install instantly via PowerShell:
```powershell
irm https://raw.githubusercontent.com/Abhishekkkk-15/env-keeper/main/install.ps1 | iex
```

### Manual Installation
Alternatively, if you prefer building from source:
```bash
go build -o env-keeper
```

---

## Getting Started

### 1. Initialize the Store
Run the init command to set up the configuration folder (located at `~/.env-keeper/store.json`) and generate a unique encryption salt:
```bash
env-keeper init
```

### 2. Set Master Password
Set the `ENV_KEEPER_PASSWORD` environment variable in your session, or the CLI will prompt you for it securely on sensitive operations.
```bash
# Windows (PowerShell)
$env:ENV_KEEPER_PASSWORD="your-master-password"

# macOS / Linux
export ENV_KEEPER_PASSWORD="your-master-password"
```

---

## Usage Guide

### Workspace Management
Workspaces isolate variables for different projects.
```bash
# List workspaces
env-keeper workspace ls

# Create a new workspace
env-keeper workspace create my-project

# Switch active workspace
env-keeper workspace use my-project
```

### Environment Management
Each workspace has independent environments (default is `dev`).
```bash
# List environments in active workspace
env-keeper env ls

# Create a new environment
env-keeper env create prod

# Switch active environment
env-keeper env use prod
```

### Managing Variables
By default, variables are encrypted using the derived master key. However, you can store keys in plaintext (no password required) using the `--plaintext` or `-p` flag.

```bash
# Set encrypted variables (accepts multiple KEY=VALUE inputs)
env-keeper set API_KEY=secret_1234 DATABASE_URL=postgres://localhost:5432

# Set plaintext variables (no master password required to access)
env-keeper set PUBLIC_URL=https://api.example.com --plaintext

# List all stored variable keys in the active context (marks plaintext variables)
env-keeper ls

# Decrypt/read a specific variable (prompts for password if encrypted, prints instantly if plaintext)
env-keeper get API_KEY
env-keeper get PUBLIC_URL

# Remove/delete an environment variable
env-keeper rm API_KEY
```

### OS Keyring Integration
To make the tool seamless to use, the CLI integrates with native OS credential stores (Windows Credential Manager, macOS Keychain, and Linux Secret Service).
- On first interactive password prompt, you will be asked if you want to save the password securely.
- Subsequent calls will retrieve the key automatically.
- Pass `--no-keyring` as a global flag to temporarily bypass keyring lookup.
- Run `env-keeper logout` to remove the password from your system keyring:
```bash
env-keeper logout
```

### Shell Integration
Inject variables from your active environment directly into the current terminal session (plaintext keys are exported immediately; encrypted keys will prompt for your master password if not cached in the keyring):
```bash
# For Bash/Zsh:
eval $(env-keeper shell)
```

---

## Remote Synchronization (Git)

`env-keeper` securely synchronizes the encrypted database to an upstream Git repository of your choice.

```bash
# 1. Setup synchronization with a remote repository
env-keeper sync setup git@github.com:yourusername/env-keeper-backup.git

# 2. Push local encrypted store to remote origin
env-keeper sync push

# 3. Pull latest encrypted store updates
env-keeper sync pull

# 4. View sync details (remote URL, status)
env-keeper sync status
```

---

## Security Architecture

1. **At-Rest Security**: The file `~/.env-keeper/store.json` contains:
   - Base64 encoded PBKDF2 salt.
   - Nonce-prepended AES-GCM ciphertext for variable values.
   - Plaintext keys (so they can be queried/listed without a password).
2. **Master Key Derivation**: The master password and the unique salt are passed through PBKDF2 with 100,000 iterations using SHA-256 to generate a 256-bit AES key.
3. **Encryption Algorithm**: AES-256 in Galois/Counter Mode (GCM), ensuring both confidentiality and authenticity. A distinct random cryptographic nonce is generated for every variable assignment.
