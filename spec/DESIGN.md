# Design (generated; do not edit)

> Painel web local para administrador operar SSH/SFTP, shell, arquivos, rede e sistema em um binário Go.  (size L)

## Architecture

**Stack:**

- **backend**: Go 1.27.1, net/http, socket.io v2, golang.org/x/crypto/ssh, pkg/sftp, creack/pty e conpty
- **frontend**: React 19, TypeScript, Vite 6, Tailwind 4, xterm.js, Monaco Editor e socket.io-client
- **storage**: localStorage do navegador, arquivos em ~/.vy-termweb e estado de sessões em memória no backend
- **packaging**: scripts shell, binários Go CGO_ENABLED=0, pacote Debian/systemd, Flatpak e GitHub Actions
- **tests**: tsc --noEmit, vite build, go vet/build e smoke tests socket em tests/*.mjs

**Structure:**

- `backend/`
- `frontend/src/`
- `packaging/`
- `scripts/`
- `tests/`
- `spec/`

## Decisions

- **D01**: Backend em Go porque um binário único embute a SPA e simplifica instalação local.
- **D02**: React 19 + Vite + TypeScript porque a SPA usa HMR em desenvolvimento e build estático embutido.
- **D03**: Socket.IO porque terminal, SFTP e scan exigem eventos bidirecionais com fallback de transporte.
- **D04**: xterm.js com PTY Unix/ConPTY porque o produto central é terminal interativo real.
- **D05**: Credenciais de painel em PBKDF2/HMAC stateless porque não há banco nem multiusuário.
- **D06**: Configurações em localStorage porque o app é single-user local e não sincroniza entre dispositivos.
- **D07**: golang.org/x/crypto/ssh e pkg/sftp porque SSH/SFTP são protocolos centrais implementados no backend.
- **D08**: Acesso amplo ao filesystem/host é deliberado para ferramenta sysadmin, limitado pelo gate de autenticação.
- **D09**: ffmpeg do host e cache em tmpdir porque thumbnails usam codecs existentes sem embutir ffmpeg.
- **D10**: systemd .deb inicia como root e dropa para usuário porque o painel deve operar com privilégios do usuário final.
- **D11**: Flatpak usa flatpak-spawn --host porque uma ferramenta sysadmin precisa alcançar o host apesar do sandbox.
- **D12**: API HTTP é interna da SPA e socket.io é o contrato principal, então OpenAPI público fica fora de escopo.
- **D13**: Tray usa implementação nativa por plataforma em Go puro onde possível (D-Bus SNI no Linux, Win32 no Windows) porque o pipeline de release depende de binários estáticos CGO_ENABLED=0.
- **D14**: macOS é a única exceção de CGO porque NSStatusItem exige Objective-C; builds darwin passam a compilar em runner macOS nativo em vez de cross-compile.

## Data Model

### CredencialPainel

Fields: origem: string env|arquivo, hash: bytes derivados, salt: bytes base64, iteracoes: inteiro positivo, caminho: string absoluto, modo: string permissões 0600

### TokenPainel

Fields: valor: string base64url, expira_em: unix seconds, assinatura: HMAC-SHA256 base64url

### TentativaLogin

Fields: ip: string cliente, instante: timestamp

### SessaoTerminal

Fields: resumeId: string estável, host: string, user: string, cols: inteiro positivo, rows: inteiro positivo, scrollback: string até 128 KiB, estado: string enum

### TunelSSH

Fields: type: string local|remote|dynamic, localPort: inteiro porta, remoteHost: string, remotePort: inteiro porta

### HopSSH

Fields: sessionId: string referência local, host: string, port: inteiro porta, user: string, credencial: string ou chave

### Vault

Fields: kdf: string PBKDF2, iteracoes: inteiro 310000, salt: base64, verify: base64 AES-GCM, hint: string, estado: string enum

### Session

Fields: id: string local, name: string obrigatória, type: string enum, host: string opcional, port: inteiro opcional, user: string opcional, password: string plaintext ou enc:v1, groupId: string opcional, jumpChain: lista até 5 ids, logging: string off|clean|raw

### SSHKey

Fields: id: string local, name: string, content: string PEM ou enc:v1, type: string RSA|ED25519|ECDSA, createdAt: unix ms

### Macro

Fields: id: string local, name: string, shortcut: string opcional, commands: lista de passos, createdAt: unix ms

### SessionGroup

Fields: id: string local, name: string, color: string opcional, defaults: objeto parcial de Session

### EntradaLocal

Fields: path: string absoluto, name: string, type: string file|dir, size: inteiro bytes, mtime: unix seconds, owner: string, permissions: string modo

### DocumentoEditor

Fields: path: string, content: string texto, mode: string local|remoto, origem: string, estado: string enum

### Thumbnail

Fields: path: string absoluto, size: inteiro 32-1024, cacheKey: sha1 hex, estado: string enum

### SessaoSFTP

Fields: sessionId: string, client: referência em memória, estado: string enum

### EntradaRemota

Fields: path: string remoto, name: string, type: string file|dir, size: inteiro bytes, mtime: unix seconds

### ArquivoRemoto

Fields: path: string remoto, content: bytes ou base64, size: inteiro bytes

### HostRede

Fields: ip: string IPv4, hostname: string, mac: string, vendor: string, latency: inteiro ms, openPorts: lista inteiros, deviceType: string

### ScanRede

Fields: subnets: lista prefixos IPv4, gateway: string IPv4, estado: string enum

### ConsultaDNS

Fields: query: string até 255, type: string A|AAAA|PTR, answers: lista strings, error: string opcional

### StatusServidor

Fields: version: string, bootId: string único por processo, uptime: seconds float, platform: string GOOS, hostname: string, memory: objeto bytes

### InfoSistema

Fields: cpu: objeto, memory: objeto, board: objeto, gpus: lista objetos, storage: lista objetos, os: objeto

### ComandoHost

Fields: nome: string executável, args: lista strings, ambiente: string host|flatpak

### Aba

Fields: id: string local, type: string enum, title: string, sessionId: string opcional, status: string enum

### Rota

Fields: path: string, tabType: string enum, sessionId: string opcional

### Idioma

Fields: lang: string en|pt-BR|es, dicionario: objeto chave-valor, persistencia: string localStorage

### LayoutSplit

Fields: mode: string none|vertical|horizontal, splitTabId: string opcional

### BuildAlvo

Fields: goos: string, goarch: string, binary: string caminho, sha256: string hex

### PacoteDeb

Fields: arch: string amd64|arm64, version: string, revision: string, service: string unit, defaults: string caminho

### Flatpak

Fields: appId: string, runtime: string, finishArgs: lista strings, bundle: string caminho

### Release

Fields: tag: string v*, assets: lista caminhos, estado: string enum

### TrayIcon

Fields: estado: string enum, tooltip: string, icone: PNG embutido bytes

### MenuItem

Fields: id: string, label: string, acao: string enum, habilitado: boolean


## Interfaces

- `POST /api/auth/setup`: setup inicial -> AUT-R02, AUT-R03, AUT-R04, AUT-R06
- `POST /api/auth/login`: login -> AUT-R06, AUT-R08, AUT-R09
- `POST /api/auth/change`: troca senha -> AUT-R07, AUT-R11
- `GET /api/system/status`: status -> SYS-R01, SYS-R12
- `GET /api/system/info`: inventário sistema -> SYS-R02, SYS-R03, SYS-R04, SYS-R05, SYS-R06, SYS-R07
- `GET /api/local-fs`: lista local -> ARQ-R01, ARQ-R02
- `GET /api/local-file`: download/leitura local -> ARQ-R03
- `POST /api/local-write`: grava texto -> ARQ-R06, ARQ-R11
- `POST /api/local-upload`: upload base64 -> ARQ-R04, ARQ-R06, ARQ-R11
- `POST /api/local-copy`: cópia local -> ARQ-R08, ARQ-R09
- `POST /api/local-move`: movimentação local -> ARQ-R09, ARQ-R10
- `DELETE /api/local-entry`: exclusão local -> ARQ-R05
- `GET /api/local-thumb`: thumbnail -> ARQ-R12, ARQ-R13, ARQ-R14
- `socket ssh-connect`: terminal SSH e retomada -> SES-R01, SES-R04, SES-R09, SES-R12
- `socket local-shell`: shell local -> SES-R08
- `socket ssh-input`: input terminal -> SES-R07, SES-R08
- `socket disconnect`: estacionamento sessão -> SES-R10, SES-R15
- `socket sftp-ls`: listagem remota -> SFT-R03, SFT-R10
- `socket sftp-download`: download remoto -> SFT-R04
- `socket sftp-upload`: upload remoto -> SFT-R05, SFT-R15
- `socket sftp-rm`: delete remoto -> SFT-R08, SFT-R15
- `socket sftp-read`: leitura editor remoto -> SFT-R07, SFT-R13
- `socket sftp-write`: escrita editor remoto -> SFT-R06, SFT-R12, SFT-R14
- `socket sftp-mkdir/rename`: mkdir rename -> SFT-R09, SFT-R15
- `socket net-scan`: scan LAN -> NET-R01, NET-R02, NET-R03, NET-R04
- `socket net-ping`: ping -> NET-R08, NET-R09
- `socket net-portscan`: portscan -> NET-R10, NET-R11
- `socket net-traceroute`: traceroute -> NET-R09, NET-R12
- `socket net-dns`: DNS -> NET-R13, NET-R14
- `screen /files`: file manager -> UI-R01, UI-R08, ARQ-R07
- `screen /session/:id`: aba terminal -> UI-R01, UI-R04
- `screen /sftp/:id`: aba SFTP -> UI-R01, UI-R04
- `screen split/multiexec`: split clipboard multiexec -> UI-R12, UI-R13
- `tray menu actions`: ações do menu de bandeja -> TRA-R03, TRA-R04, TRA-R05, TRA-R06, TRA-R07, TRA-R08

---
*Generated by `CHECK report` from `plan.yaml` — edit the source, not this file.*

